package media

import (
	"fmt"
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"tie/internal/icons"
	"tie/internal/theme"
)

const (
	maxBarWidth  = 60
	minBarWidth  = 4
	controlsGap  = "  "
	controlsSide = 2
)

type controlsLayout struct{ row, button, buttonEnd, bar, barEnd int }

func (l controlsLayout) onButton(x, y int) bool {
	return y == l.row && x >= l.button && x < l.buttonEnd
}
func (l controlsLayout) onBar(x, y int) bool { return y == l.row && x >= l.bar && x < l.barEnd }

func (l controlsLayout) fraction(x int) float64 {
	return math.Max(0, math.Min(1, float64(x-l.bar)/float64(max(1, l.barEnd-l.bar-1))))
}

func (v *Viewer) controlsView(width, row int) string {
	ui := icons.UI()
	button := ui.Pause
	if !v.playing {
		button = ui.Play
	}
	fraction, shown := v.progress()
	left, right := button+controlsGap+clock(shown)+" ", " "+clock(v.duration)
	barWidth := max(minBarWidth, min(maxBarWidth, width-lipgloss.Width(left+right)-2*controlsSide))
	knob := int(math.Round(fraction * float64(barWidth-1)))
	x := max(0, (width-lipgloss.Width(left+right)-barWidth)/2)
	v.controls = controlsLayout{row, x, x + lipgloss.Width(button), x + lipgloss.Width(left), x + lipgloss.Width(left) + barWidth}
	muted, accent := lipgloss.NewStyle().Foreground(theme.Muted), lipgloss.NewStyle().Foreground(theme.Accent)
	return strings.Repeat(" ", x) + accent.Render(button) + muted.Render(controlsGap+clock(shown)+" ") +
		accent.Render(strings.Repeat(ui.Played, knob)+ui.Knob) + muted.Render(strings.Repeat(ui.Track, barWidth-knob-1)+right)
}

func (v *Viewer) progress() (float64, time.Duration) {
	if v.scrubbing {
		return v.scrub, time.Duration(v.scrub * float64(v.duration))
	}
	if v.duration <= 0 {
		return 0, v.elapsed
	}
	return math.Min(1, float64(v.elapsed)/float64(v.duration)), v.elapsed
}

func clock(d time.Duration) string {
	seconds := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
}

func (v *Viewer) Clickable(x, y int) bool {
	return v.video != nil && (v.controls.onButton(x, y) || v.controls.onBar(x, y))
}

func (v *Viewer) Mouse(msg tea.MouseMsg) tea.Cmd {
	if v.video == nil {
		return nil
	}
	pressed := msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft
	switch {
	case pressed && v.controls.onButton(msg.X, msg.Y):
		return v.TogglePlay()
	case pressed && v.controls.onBar(msg.X, msg.Y):
		v.scrubbing, v.scrub = true, v.controls.fraction(msg.X)
	case msg.Action == tea.MouseActionMotion && v.scrubbing:
		v.scrub = v.controls.fraction(msg.X)
	case msg.Action == tea.MouseActionRelease && v.scrubbing:
		v.scrubbing, v.scrub = false, v.controls.fraction(msg.X)
		return v.Seek(time.Duration(v.scrub * float64(v.duration)))
	}
	return nil
}
