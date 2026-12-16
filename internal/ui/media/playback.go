package media

import (
	"image"
	"runtime/debug"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/ui/media/internal/decode"
	"tie/internal/ui/media/internal/graphics"
)

// animationStorage keeps an animation's frames well inside the terminal's image memory, about 320 MB in Kitty and Ghostty.
// Going over it makes the terminal throw out the oldest images, which are the interface icons.
const animationStorage = 192 << 20

func (v *Viewer) load() tea.Cmd {
	path := v.path

	return func() tea.Msg {
		if KindOf(path) != Animation {
			frames, err := Load(path)

			return loadedMsg{viewer: v, frames: frames, err: err}
		}

		anim, frames, err := decode.OpenGIF(path, Quality())

		if err == nil {
			anim.FitWithin(animationStorage, len(frames))
		}

		return loadedMsg{viewer: v, frames: frames, anim: anim, err: err}
	}
}

func (v *Viewer) loaded(msg loadedMsg) tea.Cmd {
	if msg.viewer != v {
		return nil
	}

	v.frames, v.anim, v.err = msg.frames, msg.anim, msg.err

	if animate, ok := v.renderer.(animator); ok && v.anim != nil && v.animated() {
		anim := v.anim
		v.bounds, v.sending, v.anim = anim.Bounds(), true, nil

		return v.sendFrames(animate, anim)
	}

	return v.schedule()
}

func (v *Viewer) sendFrames(animate animator, anim *decode.Animation) tea.Cmd {
	frames, id := slices.Clone(v.frames), graphics.ImageID(animationKey+v.path)

	return func() tea.Msg {
		var shown *image.RGBA
		writer := graphics.NewPNGWriter()

		for i := 0; i < len(frames) && !v.closed.Load(); i++ {
			shown = anim.FrameInto(i, shown)
			animate.SendFrame(id, i, graphics.Frame{PNG: writer.Encode(shown), Delay: frames[i].Delay})
		}

		animate.FinishAnimation(id, frames[0].Delay)

		return sentMsg{v, animate.AnimationIDs(id, len(frames))}
	}
}

func (v *Viewer) allSent(msg sentMsg) tea.Cmd {
	if v.closed.Load() {
		v.forget(msg.ids)

		return nil
	}

	v.sent, v.sending = msg.ids, false
	debug.FreeOSMemory()

	return v.schedule()
}

func (v *Viewer) playedByTerminal() bool { return len(v.sent) > 0 && len(v.sent) < len(v.frames) }

func (v *Viewer) animated() bool { return len(v.frames) > 1 }

func (v *Viewer) schedule() tea.Cmd {
	if !v.playing || v.hidden || v.sending || len(v.frames) < 2 || v.playedByTerminal() {
		return nil
	}

	generation := v.generation

	return tea.Tick(v.frames[v.current].Delay, func(time.Time) tea.Msg { return tickMsg{v, generation} })
}

type animator interface {
	SendFrame(id uint32, i int, frame graphics.Frame)
	AnimationIDs(id uint32, count int) []uint32
	FinishAnimation(id uint32, firstDelay time.Duration)
	AnimationLines(ids []uint32, cols, rows int) [][]string
	SetPlaying(id uint32, playing bool)
}
