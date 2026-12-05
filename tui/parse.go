package main

import "strings"

// Kind classifies a line printed by lib/common.sh (step, ok, warn, err, info).
type Kind int

const (
	KindRaw Kind = iota
	KindStep
	KindOK
	KindWarn
	KindErr
	KindInfo
	KindDry
	KindBanner
)

type Line struct {
	Kind Kind
	Text string
}

// prefixes printed by lib/common.sh; order matters (longest first for warn).
var prefixes = []struct {
	p string
	k Kind
}{
	{"💪 ", KindStep},
	{"✅ ", KindOK},
	{"⚠️  ", KindWarn},
	{"⚠️ ", KindWarn},
	{"❌ ", KindErr},
	{"🚀 ", KindBanner},
	{"🥳 ", KindBanner},
	{"🆙 ", KindBanner},
	{"   [dry-run] ", KindDry},
}

func parseLine(s string) Line {
	for _, x := range prefixes {
		if strings.HasPrefix(s, x.p) {
			return Line{x.k, strings.TrimSpace(strings.TrimPrefix(s, x.p))}
		}
	}
	if strings.HasPrefix(s, "   ") {
		return Line{KindInfo, strings.TrimSpace(s)}
	}
	return Line{KindRaw, s}
}

// Section is one step of a run (or one group of doctor checks) with its lines.
type Section struct {
	Title string
	Lines []Line
	Done  bool
}

func (s Section) Worst() Kind {
	worst := KindOK
	for _, l := range s.Lines {
		switch {
		case l.Kind == KindErr:
			return KindErr
		case l.Kind == KindWarn:
			worst = KindWarn
		}
	}
	return worst
}

func (s Section) Count(k Kind) int {
	n := 0
	for _, l := range s.Lines {
		if l.Kind == k {
			n++
		}
	}
	return n
}

// Log groups lines into sections as they stream in.
type Log struct {
	Pre      []Line // lines before the first step header
	Sections []Section
}

func (lg *Log) Add(raw string) Line {
	l := parseLine(raw)
	if l.Kind == KindStep {
		if n := len(lg.Sections); n > 0 {
			lg.Sections[n-1].Done = true
		}
		lg.Sections = append(lg.Sections, Section{Title: l.Text})
		return l
	}
	if n := len(lg.Sections); n > 0 {
		lg.Sections[n-1].Lines = append(lg.Sections[n-1].Lines, l)
	} else {
		lg.Pre = append(lg.Pre, l)
	}
	return l
}

func (lg *Log) Finish() {
	for i := range lg.Sections {
		lg.Sections[i].Done = true
	}
}

func (lg *Log) Total(k Kind) int {
	n := 0
	for _, s := range lg.Sections {
		n += s.Count(k)
	}
	for _, l := range lg.Pre {
		if l.Kind == k {
			n++
		}
	}
	return n
}

// All returns every line in order, with step headers included.
func (lg *Log) All() []Line {
	out := append([]Line{}, lg.Pre...)
	for _, s := range lg.Sections {
		out = append(out, Line{KindStep, s.Title})
		out = append(out, s.Lines...)
	}
	return out
}
