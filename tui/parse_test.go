package main

import (
	"bufio"
	"strings"
	"testing"
)

func TestParseLine(t *testing.T) {
	cases := []struct {
		in   string
		kind Kind
		text string
	}{
		{"💪 Homebrew", KindStep, "Homebrew"},
		{"✅ Already installed", KindOK, "Already installed"},
		{"⚠️  brew not found, skipped", KindWarn, "brew not found, skipped"},
		{"❌ 2 check(s) failed", KindErr, "2 check(s) failed"},
		{"   [dry-run] ln -s a b", KindDry, "ln -s a b"},
		{"   linked  ~/.zshrc", KindInfo, "linked  ~/.zshrc"},
		{"==> Downloading", KindRaw, "==> Downloading"},
		{"❌ ~/.zshrc is not linked to the repo (fix: dot link)", KindErr, "~/.zshrc is not linked to the repo"},
	}
	for _, c := range cases {
		got := parseLine(c.in)
		if got.Kind != c.kind || got.Text != c.text {
			t.Errorf("parseLine(%q) = %+v, want {%v %q}", c.in, got, c.kind, c.text)
		}
	}
}

func TestLogSections(t *testing.T) {
	var lg Log
	for _, l := range []string{"🚀 dotfiles v1", "💪 Homebrew", "✅ ok", "💪 Symlinks", "⚠️  missing", "❌ broken"} {
		lg.Add(l)
	}
	if len(lg.Pre) != 1 || len(lg.Sections) != 2 {
		t.Fatalf("pre=%d sections=%d", len(lg.Pre), len(lg.Sections))
	}
	if !lg.Sections[0].Done || lg.Sections[1].Done {
		t.Errorf("only finished sections are done")
	}
	if lg.Sections[0].Worst() != KindOK || lg.Sections[1].Worst() != KindErr {
		t.Errorf("worst kinds wrong")
	}
	if lg.Total(KindWarn) != 1 || lg.Total(KindErr) != 1 {
		t.Errorf("totals wrong")
	}
}

func TestParseStatus(t *testing.T) {
	s := parseStatus([]byte("version=1.2.0\nprofiles=personal work\nsync=diverged\n"))
	if s["version"] != "1.2.0" || s["sync"] != "diverged" || len(s.List("profiles")) != 2 {
		t.Errorf("parseStatus = %v", s)
	}
}

func TestScanLinesOrCR(t *testing.T) {
	sc := bufio.NewScanner(strings.NewReader("a\r10%\r100%\nb\nc"))
	sc.Split(scanLinesOrCR)
	var got []string
	for sc.Scan() {
		got = append(got, sc.Text())
	}
	if strings.Join(got, "|") != "a|10%|100%|b|c" {
		t.Errorf("got %q", got)
	}
}

func TestStripANSI(t *testing.T) {
	if got := stripANSI("\x1b[1;34m==>\x1b[0m hi"); got != "==> hi" {
		t.Errorf("got %q", got)
	}
}

func TestFixes(t *testing.T) {
	var lg Log
	for _, l := range []string{
		"💪 Symlinks", "❌ ~/.zshrc is not linked (fix: dot link)", "❌ ~/.gitconfig is not linked (fix: dot link)",
		"💪 Shell", "⚠️  Brewfile satisfied (fix: dot install bundle)", "✅ fine (fix: never shown)",
	} {
		lg.Add(l)
	}
	f := lg.Fixes()
	if len(f) != 2 || f[0].Command != "dot link" || len(f[0].Issues) != 2 || f[0].Worst != KindErr ||
		f[1].Command != "dot install bundle" || f[1].Worst != KindWarn {
		t.Fatalf("Fixes() = %+v", f)
	}
}
