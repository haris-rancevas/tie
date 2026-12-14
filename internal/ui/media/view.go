package media

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/media/internal/cells"
	"tie/internal/ui/theme"
)

func (v *Viewer) View(width, height int) string {
	body := v.body(width, max(1, height-infoRows))

	return lipgloss.Place(width, height-infoRows, lipgloss.Center, lipgloss.Center, body) + "\n\n" + v.info(width)
}

func (v *Viewer) body(width, height int) string {
	if v.notice != "" {
		return v.notice
	}

	if v.err != nil {
		return lipgloss.NewStyle().Foreground(theme.Muted).Render(v.err.Error())
	}

	if len(v.frames) == 0 || v.sending {
		return muted().Render(loadingNotice())
	}

	return strings.Join(v.lines(width, height), "\n")
}

func (v *Viewer) lines(width, height int) []string {
	if v.sent != nil {
		return v.sentLines(width, height)
	}

	if v.anim != nil {
		return v.animationLines(width, height)
	}

	img := v.frames[v.current].Image
	cols, rows := cells.Fit(img.Bounds(), width, height)

	if v.cache.frame != v.current || v.cache.cols != cols || v.cache.rows != rows {
		v.cache = rendered{v.current, cols, rows, v.renderer.Lines(img, cols, rows, v.id)}
	}

	return v.cache.lines
}

func (v *Viewer) sentLines(width, height int) []string {
	cols, rows := cells.Fit(v.bounds, width, height)

	if v.sequence == nil || v.cache.cols != cols || v.cache.rows != rows {
		animate := v.renderer.(animator)
		v.sequence, v.cache.cols, v.cache.rows = animate.AnimationLines(v.sent, cols, rows), cols, rows

		if v.playedByTerminal() {
			animate.SetPlaying(v.sent[0], v.playing)
		}
	}

	return v.sequence[min(v.current, len(v.sequence)-1)]
}

func (v *Viewer) animationLines(width, height int) []string {
	cols, rows := cells.Fit(v.anim.Bounds(), width, height)

	if v.drawn == nil || v.cache.cols != cols || v.cache.rows != rows {
		v.drawn, v.cache.cols, v.cache.rows = map[int][]string{}, cols, rows
	}

	if lines, ok := v.drawn[v.current]; ok {
		return lines
	}

	lines := v.renderer.Lines(v.anim.Frame(v.current), cols, rows, v.id)
	v.drawn[v.current] = lines

	return lines
}
