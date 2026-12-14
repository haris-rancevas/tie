package assist

import (
	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/core/lsp"
	"tie/internal/core/lsp/project"
	"tie/internal/core/snippet"
	"tie/internal/feature/assist/internal/completion"
	"tie/internal/feature/assist/internal/popup"
	"tie/internal/feature/assist/internal/server"
	"tie/internal/feature/editor"
	"tie/internal/ui"
)

type Model struct {
	*server.Session
	popup                *popup.Renderer
	cfg                  *config.Config
	activeEditor         func() *editor.Model
	area                 ui.Area
	top, bottom          int
	completion           *completion.Model
	completionStart      buffer.Pos
	snippet              *snippet.Session
	pendingAccept        pendingAccept
	completionDocsHidden bool
	signature            *popup.Hint

	hover hover
}

type DiagnosticsMsg = server.DiagnosticsMsg
type Symbols = server.Symbols

type Effect struct {
	Status        string
	Symbols       *Symbols
	Missing       *project.Server
	Restarted     string
	RestartFailed string
	Jump          *lsp.Location
	Save          *editor.Model
}

func New(root string, cfg *config.Config, active func() *editor.Model) *Model {
	return &Model{Session: server.New(root, cfg), cfg: cfg, activeEditor: active, popup: popup.New()}
}
