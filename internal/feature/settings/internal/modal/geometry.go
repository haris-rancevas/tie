package modal

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/feature/settings/internal/panel"
	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/overlay"
	"tie/internal/ui/theme"
)

const (
	title     = "Settings"
	marginX   = 4
	marginY   = 1
	maxHeight = 32
	paddingX  = 2
	// The frame's edge rows already leave a row's worth of space above and below.
	paddingY      = 0
	border        = 1
	sectionsWidth = 22
	sectionsGap   = 3
)

type Geometry struct {
	W, H         int
	HeaderHeight int
	backHover    bool
}

func (w Geometry) frame() ui.Area {
	content := sectionsWidth + sectionsGap + panel.PageWidth + 2*(border+paddingX)
	width := max(0, min(content, w.W-2*marginX))
	height := max(0, min(maxHeight, w.H-2*marginY))

	return ui.Area{X: (w.W - width) / 2, Y: (w.H - height) / 2, W: width, H: height}
}

func (w Geometry) inner() ui.Area {
	f := w.frame()
	inset := border + paddingX

	return ui.Area{X: f.X + inset, Y: f.Y + border + paddingY, W: max(0, f.W-2*inset), H: max(0, f.H-2*(border+paddingY))}
}

func (w Geometry) page() ui.Area {
	in := w.inner()
	offset := sectionsWidth + sectionsGap

	return ui.Area{X: in.X + offset, Y: in.Y, W: max(0, in.W-offset), H: in.H}
}

func (w Geometry) sections() ui.Area {
	in := w.inner()

	return ui.Area{X: in.X, Y: in.Y + w.HeaderHeight, W: sectionsWidth, H: max(0, in.H-w.HeaderHeight)}
}

func (w Geometry) Draw(screen string, panel *panel.Model) string {
	in, page, sections := w.inner(), w.page(), w.sections()
	left := lipgloss.NewStyle().Width(sectionsWidth).Height(in.H).Render(
		w.header() + strings.Repeat("\n", w.HeaderHeight) + panel.SectionsView(sections.W, sections.H))
	divider := strings.TrimSuffix(strings.Repeat(" "+lipgloss.NewStyle().Foreground(theme.Border).Render(icons.UI().Resize)+" \n", in.H), "\n")
	right := lipgloss.NewStyle().Width(page.W).Height(page.H).Render(panel.View(page.W, page.H, true))
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, divider, right)
	frame := w.frame()
	screen = overlay.Draw(screen, theme.Modal().Padding(paddingY, paddingX).Render(body), frame.X, frame.Y)

	if box, x, y, open := panel.Dropdown(); open {
		screen = overlay.Draw(screen, box, min(page.X+x, w.W-lipgloss.Width(box)), page.Y+y)
	}

	return screen
}

func (w Geometry) header() string {
	color := theme.Muted
	if w.backHover {
		color = theme.Accent
	}
	style := lipgloss.NewStyle().Foreground(color)
	return icons.BackButton(style) + " " + style.Render(title)
}
