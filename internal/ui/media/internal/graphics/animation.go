package graphics

import (
	"fmt"
	"time"
)

type Frame struct {
	PNG   []byte
	Delay time.Duration
}

func frameID(id uint32, i int) uint32 { return ImageID(fmt.Sprintf("%d#%d", id, i)) }

func (k *Kitty) SendFrame(id uint32, i int, frame Frame) {
	k.mu.Lock()
	defer k.mu.Unlock()

	switch {
	case !k.Animates:
		k.sendWith(&k.frameBuffers, fmt.Sprintf("a=t,f=100,i=%d", frameID(id, i)), frame.PNG)
		k.sent[frameID(id, i)] = placed{}
	case i == 0:
		k.sendWith(&k.frameBuffers, fmt.Sprintf("a=t,f=100,i=%d", id), frame.PNG)
		k.sent[id] = placed{}
	default:
		k.sendWith(&k.frameBuffers, fmt.Sprintf("a=f,f=100,i=%d,z=%d", id, frame.Delay.Milliseconds()), frame.PNG)
	}
}

func (k *Kitty) FinishAnimation(id uint32, firstDelay time.Duration) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.frameBuffers = commandBuffers{}

	if k.Animates {
		k.send(fmt.Sprintf("a=a,i=%d,r=1,z=%d", id, firstDelay.Milliseconds()), nil)
	}
}

func (k *Kitty) AnimationIDs(id uint32, count int) []uint32 {
	if k.Animates {
		return []uint32{id}
	}

	ids := make([]uint32, count)

	for i := range ids {
		ids[i] = frameID(id, i)
	}

	return ids
}

func (k *Kitty) AnimationLines(ids []uint32, cols, rows int) [][]string {
	k.mu.Lock()
	defer k.mu.Unlock()
	lines := make([][]string, len(ids))

	for i, id := range ids {
		if was := k.sent[id]; was.cols != cols || was.rows != rows {
			k.send(fmt.Sprintf("a=d,d=i,i=%d", id), nil)
			k.send(fmt.Sprintf("a=p,U=1,i=%d,c=%d,r=%d", id, cols, rows), nil)
			k.sent[id] = placed{cols: cols, rows: rows}
		}

		lines[i] = placeholderLines(id, cols, rows)
	}

	return lines
}

func (k *Kitty) SetPlaying(id uint32, playing bool) {
	if !k.Animates {
		return
	}

	state := 1

	if playing {
		state = 3
	}

	k.mu.Lock()
	defer k.mu.Unlock()
	k.send(fmt.Sprintf("a=a,i=%d,s=%d,v=1", id, state), nil)
}
