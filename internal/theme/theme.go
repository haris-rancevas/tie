// Package theme holds the colors and styles shared by all UI components.
package theme

import "github.com/charmbracelet/lipgloss"

const (
	SyntaxStyle = "monokai" // chroma style name
)

var (
	Bg        = lipgloss.Color("#1e1f22")
	PanelBg   = lipgloss.Color("#18191b")
	Border    = lipgloss.Color("#2f3136")
	Fg        = lipgloss.Color("#d4d4d4")
	Muted     = lipgloss.Color("#6b6f76")
	Accent    = lipgloss.Color("#4fa3ff")
	SelBg     = lipgloss.Color("#264f78")
	MatchBg   = lipgloss.Color("#6b5a1e")
	CursorRow = lipgloss.Color("#26282c")
	ErrorFg   = lipgloss.Color("#f14c4c")
	WarnFg    = lipgloss.Color("#cca700")

	Gutter       = lipgloss.NewStyle().Foreground(Muted)
	GutterActive = lipgloss.NewStyle().Foreground(Fg)
	Dir          = lipgloss.NewStyle().Foreground(Fg).Bold(true)
	TreeSel      = lipgloss.NewStyle().Background(SelBg).Foreground(lipgloss.Color("#ffffff"))
	TreeHover    = lipgloss.NewStyle().Background(CursorRow)
	TabBar       = lipgloss.NewStyle().Background(PanelBg)
	Tab          = lipgloss.NewStyle().Background(PanelBg).Foreground(Muted)
	TabActive    = lipgloss.NewStyle().Background(Bg).Foreground(lipgloss.Color("#ffffff")).Bold(true)
	TabAccent    = lipgloss.NewStyle().Background(Bg).Foreground(Accent)
	Status       = lipgloss.NewStyle().Background(Accent).Foreground(lipgloss.Color("#0b0c0e"))
	StatusMuted  = lipgloss.NewStyle().Background(lipgloss.Color("#2b2d31")).Foreground(Fg)
	Prompt       = lipgloss.NewStyle().Background(lipgloss.Color("#2b2d31")).Foreground(lipgloss.Color("#ffffff"))
)
