package media

import (
	"os"
	"sync"
)

type Terminal struct {
	*os.File
	mu sync.Mutex
}

var screen = &Terminal{File: os.Stdout}

func Screen() *Terminal { return screen }

func (t *Terminal) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	return t.File.Write(p)
}

func (t *Terminal) WriteString(s string) (int, error) { return t.Write([]byte(s)) }
