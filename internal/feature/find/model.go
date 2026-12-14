package find

import (
	"tie/internal/ui"
)

type Action int

const (
	None Action = iota
	Edited
	Next
	Previous
	Close
)

type Model struct {
	ui.Placed
	position       func(query string) (int, int)
	focused        func() bool
	query          string
	previous, next ui.Span
}

func New(position func(string) (int, int), focused func() bool) *Model {
	return &Model{position: position, focused: focused}
}
