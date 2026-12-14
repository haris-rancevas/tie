package popup

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/core/lsp"
	"tie/internal/feature/editor"
	"tie/internal/ui/theme"
)

const callKeys = "(,)"

const signatureFrame = 4

func IsCallKey(msg tea.KeyMsg) bool {
	return msg.Type == tea.KeyRunes && len(msg.Runes) == 1 && strings.ContainsRune(callKeys, msg.Runes[0])
}

type Hint struct {
	path string
	row  int
	help *lsp.Signature
}

func NewHint(path string, row int, help *lsp.Signature) *Hint { return &Hint{path, row, help} }

func (h *Hint) ShowsAt(e *editor.Model) bool {
	return h != nil && e != nil && e.Path == h.path && e.Buf.Cursor.Row == h.row
}

func (h *Hint) Box(width int) string {
	start, end := h.help.Active[0], h.help.Active[1]
	label := h.help.Label[:start] + lipgloss.NewStyle().Foreground(theme.Accent).Bold(true).Render(h.help.Label[start:end]) + h.help.Label[end:]

	return popupBox().Render(ansi.Truncate(label, width-signatureFrame, "…"))
}

func (h *Hint) Centre() int { return signatureFrame / 2 }
