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
	Fix  string // command from a trailing "(fix: <command>)", printed by `dot doctor`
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
			text, fix := splitFix(strings.TrimSpace(strings.TrimPrefix(s, x.p)))
			return Line{Kind: x.k, Text: text, Fix: fix}
		}
	}
	if strings.HasPrefix(s, "   ") {
		return Line{Kind: KindInfo, Text: strings.TrimSpace(s)}
	}
	return Line{Kind: KindRaw, Text: s}
}

// splitFix separates "text (fix: command)" into its parts.
func splitFix(s string) (string, string) {
	i := strings.LastIndex(s, " (fix: ")
	if i < 0 || !strings.HasSuffix(s, ")") {
		return s, ""
	}
	return s[:i], s[i+len(" (fix: ") : len(s)-1]
}

// Fix is one remedy offered by doctor, with the problems it addresses.
type Fix struct {
	Command string
	Issues  []string
	Worst   Kind
}

// Fixes groups the doctor's failed checks by their fix command, in order.
func (lg *Log) Fixes() []Fix {
	var out []Fix
	idx := map[string]int{}
	for _, l := range lg.All() {
		if l.Fix == "" || (l.Kind != KindErr && l.Kind != KindWarn) {
			continue
		}
		i, ok := idx[l.Fix]
		if !ok {
			i = len(out)
			idx[l.Fix] = i
			out = append(out, Fix{Command: l.Fix, Worst: KindWarn})
		}
		out[i].Issues = append(out[i].Issues, l.Text)
		if l.Kind == KindErr {
			out[i].Worst = KindErr
		}
	}
	return out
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
		out = append(out, Line{Kind: KindStep, Text: s.Title})
		out = append(out, s.Lines...)
	}
	return out
}
