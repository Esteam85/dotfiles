package main

import "github.com/charmbracelet/lipgloss"

var (
	cPink   = lipgloss.AdaptiveColor{Light: "#D6336C", Dark: "#FF6AC1"}
	cPurple = lipgloss.AdaptiveColor{Light: "#6F42C1", Dark: "#B48EFF"}
	cBlue   = lipgloss.AdaptiveColor{Light: "#1C64F2", Dark: "#6CB6FF"}
	cGreen  = lipgloss.AdaptiveColor{Light: "#18794E", Dark: "#5AF78E"}
	cYellow = lipgloss.AdaptiveColor{Light: "#A35200", Dark: "#F3F99D"}
	cRed    = lipgloss.AdaptiveColor{Light: "#C62828", Dark: "#FF5C57"}
	cDim    = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#8B8FA3"}
	cFaint  = lipgloss.AdaptiveColor{Light: "#D1D5DB", Dark: "#3B3F51"}

	sTitle  = lipgloss.NewStyle().Bold(true)
	sDim    = lipgloss.NewStyle().Foreground(cDim)
	sOK     = lipgloss.NewStyle().Foreground(cGreen)
	sWarn   = lipgloss.NewStyle().Foreground(cYellow)
	sErr    = lipgloss.NewStyle().Foreground(cRed)
	sAccent = lipgloss.NewStyle().Foreground(cPink).Bold(true)
	sStep   = lipgloss.NewStyle().Foreground(cBlue).Bold(true)

	sBadge = lipgloss.NewStyle().Padding(0, 1).Bold(true)
	sPanel = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(cFaint).Padding(0, 1)
	sHelp  = lipgloss.NewStyle().Foreground(cDim)

	sCursor   = lipgloss.NewStyle().Foreground(cPink).Bold(true)
	sSelected = lipgloss.NewStyle().Foreground(cPink).Bold(true)
)

func badge(text string, fg, bg lipgloss.TerminalColor) string {
	return sBadge.Foreground(fg).Background(bg).Render(text)
}

var logo = []string{
	"     ██            ██   ",
	" ▄█████  ▄████▄  ██████ ",
	" ██  ██  ██  ██    ██   ",
	" ▀█████  ▀████▀    ▀███ ",
}

func renderLogo() string {
	colors := []lipgloss.TerminalColor{cPink, cPink, cPurple, cBlue}
	out := ""
	for i, l := range logo {
		out += lipgloss.NewStyle().Foreground(colors[i]).Bold(true).Render(l)
		if i < len(logo)-1 {
			out += "\n"
		}
	}
	return out
}
