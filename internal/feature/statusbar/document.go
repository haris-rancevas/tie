package statusbar

import (
	"cmp"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/core/diag"
	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func file(e Document, relativePath, linkIcon, link string) segment {
	filePath, dirty, readOnly := e.FileState()
	folder, name := filepath.Split(relativePath)
	path := []part{{Text: folder, Link: true}, {Text: name, Link: true, Bold: true, Color: theme.Fg}}
	after := []part{{Text: ui.UnsavedMark(dirty) + readOnlyMark(readOnly)}}

	if link != "" {
		after = append(after, part{Text: " " + icons.UI().Breadcrumb + " "})

		if linkIcon != "" {
			after = append(after, part{Text: linkIcon + " "})
		}

		after = append(after, part{Text: link, Color: theme.Muted})
	}

	item := copyable(icons.For(filePath, false, false).Glyph, path, copyPathAction, after...)
	item.Shrink = func(overflow int) segment {
		if short, ok := squeeze(link, overflow); ok {
			return file(e, relativePath, linkIcon, short)
		}

		return file(e, shorterPath(relativePath), "", "")
	}

	return item
}

func readOnlyMark(readOnly bool) string {
	if readOnly {
		return " [RO]"
	}

	return ""
}

func cursor(e Document) segment {
	c := e.CursorPosition()

	return plain(fmt.Sprintf("%d:%d", c.Row+1, c.Col+1))
}

func symbol(e Document) segment {
	name := e.SymbolAtCursor()

	if name == "" {
		return segment{}
	}

	return plain(icons.Label(icons.UI().Symbol, name))
}

func diagnostics(e Document) segment {
	var parts []part
	var text strings.Builder

	for _, severity := range diag.Problems() {
		index, total := e.ProblemPosition(severity)

		if total == 0 {
			continue
		}

		if len(parts) > 0 {
			parts = append(parts, part{Text: " "})
		}

		parts = append(parts, part{Text: ui.CountLabel(ui.SeverityGlyph(severity), problemCount(index, total)), Color: ui.SeverityColor(severity), Action: nextActions[severity]})
	}

	if len(parts) == 0 {
		return segment{}
	}

	for _, p := range parts {
		text.WriteString(p.Text)
	}

	return segment{Text: text.String(), Style: theme.StatusMuted, Parts: parts, HoverIcon: icons.UI().Jump}
}

var nextActions = map[diag.Severity]string{diag.SevError: nextErrorAction, diag.SevWarning: nextWarningAction}

func problemCount(index, total int) string {
	if index == 0 {
		return fmt.Sprint(total)
	}

	return fmt.Sprintf("%0*d/%d", len(fmt.Sprint(total)), index, total)
}

func lineEnding(e Document) segment {
	label := "LF"

	if e.UsesCRLF() {
		label = "CRLF"
	}

	return button(label, lineEndingAction, theme.StatusMuted)
}

const serverLabel = "LSP"

func server(name, state string, color lipgloss.TerminalColor) segment {
	if state == "" {
		return segment{}
	}

	label := cmp.Or(name, serverLabel)
	item := button(label+" "+state, serverAction, dim())
	item.Parts = []part{{Text: label, Link: true}, {Text: " "}, {Text: state, Color: color}}

	return item
}

func language(e Document) segment { return plain(e.Language()) }

func encoding(Document) segment { return plain("UTF-8") }

func forEditor(active func() Document, makeSegment func(Document) segment) source {
	return func() segment {
		if e := active(); e != nil {
			return makeSegment(e)
		}

		return segment{}
	}
}
