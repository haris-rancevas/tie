package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/window"
)

type Clipboard = window.Clipboard

type Model interface {
	tea.Model
	SetVersion(string)
	UsePlainGlyphs()
	UseX11PointerNames()
	OpenOnStart(string)
	Close()
}

func New(root string, clip Clipboard, cfg *config.Config) Model {
	return routing.New(root, clip, cfg)
}
