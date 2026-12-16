package statusbar

import (
	"time"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/core/buffer"
	"tie/internal/core/diag"
)

type Document interface {
	FileState() (path string, dirty, readOnly bool)
	CursorPosition() buffer.Pos
	UsesCRLF() bool
	Language() string
	SymbolAtCursor() string
	ProblemPosition(diag.Severity) (int, int)
}

type Context struct {
	Editor                                            Document
	RelativePath, Message, Branch, Server, ServerName string
	// Media describes the image or video in the active tab.
	Media string
	// Link is where the link under the pointer in a preview goes.
	Link, LinkIcon         string
	Ahead, Behind, Changed int
	Color                  lipgloss.TerminalColor
}

func (m *Model) sourcesForLayout() map[string]source {
	active := func() Document { return m.context.Editor }

	return map[string]source{
		"settings":    settings,
		"palette":     palette,
		"clock":       func() segment { return clock(time.Now()) },
		"message":     func() segment { return message(m.context.Message) },
		"media":       func() segment { return message(m.context.Media) },
		"gitBranch":   func() segment { return branch(m.context.Branch, m.context.Ahead, m.context.Behind, m.context.Changed) },
		"lsp":         func() segment { return server(m.context.ServerName, m.context.Server, m.context.Color) },
		"file":        forEditor(active, func(e Document) segment { return file(e, m.context.RelativePath, m.context.LinkIcon, m.context.Link) }),
		"cursor":      forEditor(active, cursor),
		"symbol":      forEditor(active, symbol),
		"diagnostics": forEditor(active, diagnostics),
		"language":    forEditor(active, language),
		"lineEnding":  forEditor(active, lineEnding),
		"encoding":    forEditor(active, encoding),
	}
}
