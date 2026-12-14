package input

import (
	"time"

	"tie/internal/core/buffer"
)

type Clicks struct {
	pos   buffer.Pos
	at    time.Time
	count int
}

func (c *Clicks) register(p buffer.Pos, at time.Time, window time.Duration) int {
	isRepeat := p == c.pos && at.Sub(c.at) < window

	if !isRepeat {
		c.count = 0
	}

	c.count = c.count%3 + 1
	c.pos, c.at = p, at

	return c.count
}

func (c *Clicks) Press(b *buffer.Buffer, p buffer.Pos, extend bool, at time.Time, window time.Duration) {
	switch c.register(p, at, window) {
	case 2:
		b.Select(b.WordBounds(p))
	case 3:
		b.Select(b.LineBounds(p.Row))
	default:
		placeCursor(b, p, extend)
	}
}

func placeCursor(b *buffer.Buffer, p buffer.Pos, extend bool) {
	b.MoveTo(p, extend)

	if !extend {
		b.Select(p, p)
	}
}
