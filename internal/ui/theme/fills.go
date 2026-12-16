package theme

import "github.com/charmbracelet/lipgloss"

// Shares of the text colour over the background, measured on T3 Code's reference screens.
const (
	menuHighlightShare = 0.083
	menuBorderShare    = 0.10
	menuDividerShare   = 0.04
	crumbHoverShare    = 0.045
	tabShare           = 0.044
	tabHoverShare      = tabShare * 0.35
	treeSelectedShare  = 0.12
	treeHoverShare     = 0.10
	guideShare         = 0.05
)

// shortcut: a terminal that does not report its background is taken as black; read the theme's mode if light terminals need it.
const unknownSurface = lipgloss.Color("#000000")

var (
	// Surface is the colour under everything: the theme background, else the terminal's.
	Surface lipgloss.Color

	MenuHighlight, MenuBorder, MenuDivider, CrumbHover lipgloss.Color
	TabFill, TabHoverFill, TreeSelected, TreeHoverFill lipgloss.Color

	terminalBackground lipgloss.Color
)

// SetTerminalBackground records the terminal's own background, used when the theme leaves it unset.
func SetTerminalBackground(hex string) { terminalBackground = lipgloss.Color(hex) }

func applyFills() {
	Surface = Bg

	if Surface == "" {
		Surface = terminalBackground
	}

	if Surface == "" {
		Surface = unknownSurface
	}

	MenuHighlight, MenuBorder, MenuDivider = fill(menuHighlightShare), fill(menuBorderShare), fill(menuDividerShare)
	CrumbHover, TabFill, TabHoverFill = fill(crumbHoverShare), fill(tabShare), fill(tabHoverShare)
	TreeSelected, TreeHoverFill = fill(treeSelectedShare), tint(Accent, treeHoverShare)
}

func fill(share float64) lipgloss.Color { return tint(Fg, share) }

// tint mixes a colour over the surface. A theme colour that is not hex falls back to the theme's hover fill.
func tint(color lipgloss.Color, share float64) lipgloss.Color {
	if mixed := Mix(Surface, color, share); mixed != Surface {
		return mixed
	}

	return HoverBg
}

// Over mixes the text colour over a fill, for lines drawn on top of it.
func Over(fill lipgloss.Color) lipgloss.Color { return Mix(fill, Fg, guideShare) }
