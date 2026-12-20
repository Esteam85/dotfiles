package main

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// capture runs `dot <args>` and returns its stdout (used for --porcelain loaders).
func (e Engine) capture(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, e.dot(), args...)
	cmd.Env = append(os.Environ(), "DOTFILES_PATH="+e.Path)
	out, err := cmd.Output()
	return string(out), err
}

// listRow is one rendered line of a scrolling list; cursor marks the selected one.
type listRow struct {
	text   string
	cursor bool
}

// renderWindow draws at most maxRows rows, scrolled so the cursor row stays visible.
func renderWindow(rows []listRow, maxRows int) string {
	at := 0
	for i, r := range rows {
		if r.cursor {
			at = i
		}
	}
	start := max(0, min(at-maxRows/2, len(rows)-maxRows))
	var b strings.Builder
	for i := start; i < len(rows) && i < start+maxRows; i++ {
		if rows[i].cursor {
			b.WriteString(sCursor.Render("❯ ") + rows[i].text + "\n")
		} else {
			b.WriteString("  " + rows[i].text + "\n")
		}
	}
	return b.String()
}
