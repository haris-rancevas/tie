package graphics

import (
	"fmt"
	"image"
)

func (k *Kitty) drop(id uint32) {
	k.send(fmt.Sprintf("a=d,d=I,i=%d", id), nil)
	delete(k.sent, id)
}

func (k *Kitty) Forget(img image.Image) {
	k.mu.Lock()
	defer k.mu.Unlock()

	for id, was := range k.sent {
		if was.img == img {
			k.drop(id)
		}
	}
}

func (k *Kitty) ForgetID(id uint32) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.drop(id)
}

func (k *Kitty) Cleanup() {
	k.mu.Lock()
	defer k.mu.Unlock()

	for id := range k.sent {
		k.drop(id)
	}
}
