package theme

import (
	"github.com/charmbracelet/lipgloss"
)

// Tokyo Night hex palette.
const (
	Bg       = "#1a1b26"
	Fg       = "#a9b1d6"
	Comment  = "#565f89"
	FgDark   = "#707a8c"
	Red      = "#f7768e"
	Orange   = "#ff9e64"
	Yellow   = "#e0af68"
	Green    = "#9ece6a"
	Teal     = "#73daca"
	Blue     = "#7aa2f7"
	Purple   = "#bb9af7"
	Cyan     = "#7dcfff"
	BgDark   = "#222436"
	BgHl     = "#292e42"
	BrightFg = "#c0caf5"
	BrightBlue = "#65bcff"
)

// Color exposes raw hex values for external use.
var Color = struct {
	Bg       string
	Fg       string
	Comment  string
	FgDark   string
	Red      string
	Orange   string
	Yellow   string
	Green    string
	Teal     string
	Blue     string
	Purple   string
	Cyan     string
	BgDark   string
	BgHl     string
	BrightFg string
	BrightBlue string
}{
	Bg:         Bg,
	Fg:         Fg,
	Comment:    Comment,
	FgDark:     FgDark,
	Red:        Red,
	Orange:     Orange,
	Yellow:     Yellow,
	Green:      Green,
	Teal:       Teal,
	Blue:       Blue,
	Purple:     Purple,
	Cyan:       Cyan,
	BgDark:     BgDark,
	BgHl:       BgHl,
	BrightFg:   BrightFg,
	BrightBlue: BrightBlue,
}

// Pre-built lipgloss Styles.
var (
	// Theme styles
	StatusStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Fg)).
		Background(lipgloss.Color(BgDark)).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(FgDark))

	TitleStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(BrightBlue)).
		Bold(true)

	ErrorStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Red))

	SuccessStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Green))

	SelectionStyle = lipgloss.NewStyle().
		Background(lipgloss.Color(BgHl)).
		Foreground(lipgloss.Color(BrightFg))

	// Reusable component styles for the UI layer
	LineStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Fg))

	FileItem = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Fg))

	FgDarkStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(FgDark))

	HelpStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Comment))

	Prompt = lipgloss.NewStyle().
		Foreground(lipgloss.Color(BrightBlue))

	SearchPrompt = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Yellow))

	SearchQuery = lipgloss.NewStyle().
		Foreground(lipgloss.Color(BrightFg))

	StatusError = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Red))

	StatusSuccess = lipgloss.NewStyle().
		Foreground(lipgloss.Color(Green))
)
