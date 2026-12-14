package popup

import (
	"fmt"
	"strings"

	"tie/internal/core/lsp"
)

func (s *Renderer) Describe(item lsp.CompletionItem, width int) string {
	width = min(width, popupW)

	if item.Detail == "" && item.Documentation == "" {
		return ""
	}

	key := fmt.Sprint(width, "\x00", item.Detail, "\x00", item.Documentation)

	if key != s.described.key {
		var md strings.Builder

		if item.Detail != "" {
			fmt.Fprintf(&md, "```\n%s\n```\n\n", item.Detail)
		}

		md.WriteString(item.Documentation)
		s.described.key, s.described.text = key, strings.Join(fitPopupTo(strings.Split(s.markdownAt(md.String(), width), "\n"), width), "\n")
	}

	return s.described.text
}
