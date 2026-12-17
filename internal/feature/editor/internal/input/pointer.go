package input

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/feature/editor/internal/viewport"
)

const (
	WheelColumns = 5
	AxisLock     = 200 * time.Millisecond
)

type wheelEvent struct {
	sideways bool
	at       time.Time
}

type Pointer struct {
	Dragging    bool
	OnMinimap   bool
	minimapGrab int
	clicks      Clicks
	Now         func() time.Time
	lastWheel   wheelEvent
}

func (m *Pointer) Handle(v *viewport.Viewport, settings config.Settings, msg tea.MouseMsg) {
	switch {
	case tea.MouseEvent(msg).IsWheel():
		m.wheel(v, settings.WordWrap, msg)
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft && v.OnMinimap(msg.X, msg.Y):
		m.grabMinimap(v, msg.Y)
	case msg.Action == tea.MouseActionMotion && m.OnMinimap:
		v.ShowFrom(v.Minimap().FirstShownForSlider(msg.Y - m.minimapGrab))
	case msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft:
		m.Dragging = true
		m.clicks.Press(v.Buf, v.PosAtPoint(msg.X, msg.Y), msg.Shift, m.Now(), settings.MultiClick())
	case msg.Action == tea.MouseActionMotion && m.Dragging:
		v.Buf.MoveTo(v.PosAtPoint(msg.X, msg.Y), true)
		v.Follow()
	case msg.Action == tea.MouseActionRelease:
		m.Dragging, m.OnMinimap = false, false
	}
}

func (m *Pointer) grabMinimap(v *viewport.Viewport, y int) {
	overview := v.Minimap()

	if top, bottom := overview.Slider(); y < top || y > bottom {
		v.ShowFrom(overview.LineAt(y) - (overview.LastShown-overview.FirstShown)/2)
	}

	top, _ := v.Minimap().Slider()
	m.OnMinimap, m.minimapGrab = true, y-top
}

func (m *Pointer) wheel(v *viewport.Viewport, wrap bool, msg tea.MouseMsg) {
	sideways := msg.Shift || msg.Button == tea.MouseButtonWheelLeft || msg.Button == tea.MouseButtonWheelRight

	if m.otherAxisMidGesture(sideways, wrap) {
		return
	}

	back := msg.Button == tea.MouseButtonWheelUp || msg.Button == tea.MouseButtonWheelLeft

	switch {
	case sideways && back:
		v.ScrollSideways(-WheelColumns)
	case sideways:
		v.ScrollSideways(WheelColumns)
	case back:
		v.Scroll(-3)
	default:
		v.Scroll(3)
	}
}

func (m *Pointer) otherAxisMidGesture(sideways, wrap bool) bool {
	if sideways && wrap {
		return true
	}

	now := m.Now()

	if sideways != m.lastWheel.sideways && now.Sub(m.lastWheel.at) < AxisLock {
		return true
	}

	m.lastWheel = wheelEvent{sideways, now}

	return false
}
