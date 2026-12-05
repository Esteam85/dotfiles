package main

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Engine runs the bash `dot` CLI, which does the real work. The TUI is only a front-end.
type Engine struct {
	Path   string // repo root ($DOTFILES_PATH)
	DryRun bool
}

func newEngine() Engine {
	p := os.Getenv("DOTFILES_PATH")
	if p == "" {
		home, _ := os.UserHomeDir()
		p = filepath.Join(home, ".dotfiles")
	}
	return Engine{Path: p, DryRun: os.Getenv("DRY_RUN") == "1"}
}

func (e Engine) dot() string { return filepath.Join(e.Path, "bin", "dot") }

func (e Engine) command(ctx context.Context, env []string, args ...string) *exec.Cmd {
	if e.DryRun {
		args = append([]string{"--dry-run"}, args...)
	}
	cmd := exec.CommandContext(ctx, e.dot(), args...)
	cmd.Env = append(os.Environ(),
		"DOTFILES_PATH="+e.Path,
		"NONINTERACTIVE=1",
		"HOMEBREW_NO_ENV_HINTS=1",
	)
	cmd.Env = append(cmd.Env, env...)
	return cmd
}

// Status is `dot status --porcelain`, parsed.
type Status map[string]string

func (s Status) List(key string) []string { return strings.Fields(s[key]) }

func parseStatus(out []byte) Status {
	s := Status{}
	for _, line := range strings.Split(string(out), "\n") {
		if k, v, ok := strings.Cut(line, "="); ok {
			s[k] = v
		}
	}
	return s
}

type statusMsg struct {
	status  Status
	fetched bool
	err     error
}

func (e Engine) loadStatus(fetch bool) tea.Cmd {
	return func() tea.Msg {
		args := []string{"status", "--porcelain"}
		if fetch {
			args = append(args, "--fetch")
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, e.dot(), args...)
		cmd.Env = append(os.Environ(), "DOTFILES_PATH="+e.Path)
		out, err := cmd.Output()
		return statusMsg{status: parseStatus(out), fetched: fetch, err: err}
	}
}

// Streaming runs ---------------------------------------------------------------

type lineMsg struct {
	run  int
	line string
}

type doneMsg struct {
	run int
	err error
}

// stream starts `dot args...` and returns a channel with one lineMsg per output
// line (stdout and stderr merged) followed by a single doneMsg.
func (e Engine) stream(run int, keepSudo bool, env []string, args ...string) (<-chan tea.Msg, context.CancelFunc) {
	ch := make(chan tea.Msg, 512)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer close(ch)
		if keepSudo && !e.DryRun {
			go sudoKeepAlive(ctx)
		}
		pr, pw := io.Pipe()
		cmd := e.command(ctx, env, args...)
		cmd.Stdout, cmd.Stderr = pw, pw
		// Background daemons (colima, brew services) may inherit the pipe: do not wait for them.
		cmd.WaitDelay = 2 * time.Second
		if err := cmd.Start(); err != nil {
			ch <- doneMsg{run, err}
			return
		}
		waitErr := make(chan error, 1)
		go func() { err := cmd.Wait(); pw.Close(); waitErr <- err }()

		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		sc.Split(scanLinesOrCR)
		for sc.Scan() {
			if line := strings.TrimRight(sc.Text(), " \t"); line != "" {
				ch <- lineMsg{run, stripANSI(line)}
			}
		}
		_, _ = io.Copy(io.Discard, pr)
		ch <- doneMsg{run, <-waitErr}
	}()
	return ch, cancel
}

func listen(ch <-chan tea.Msg) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil
		}
		return msg
	}
}

// scanLinesOrCR splits on \n and on \r, so progress bars (curl, brew) that
// redraw a line with \r become separate lines instead of one huge one.
func scanLinesOrCR(data []byte, atEOF bool) (int, []byte, error) {
	if atEOF && len(data) == 0 {
		return 0, nil, nil
	}
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		return i + 1, data[:i], nil
	}
	if atEOF {
		return len(data), data, nil
	}
	return 0, nil, nil
}

// stripANSI removes terminal escape sequences that tools print even without a TTY.
func stripANSI(s string) string {
	if !strings.Contains(s, "\x1b") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == 0x1b && i+1 < len(s) && s[i+1] == '[' {
			j := i + 2
			for j < len(s) && (s[j] < 0x40 || s[j] > 0x7e) {
				j++
			}
			i = j
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// sudoKeepAlive refreshes the cached sudo ticket while a long install runs,
// so Homebrew and macOS defaults never stop to ask for a password mid-run.
func sudoKeepAlive(ctx context.Context) {
	t := time.NewTicker(45 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_ = exec.Command("sudo", "-n", "-v").Run()
		}
	}
}
