package input

import (
	"regexp"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/core/buffer"
	"tie/internal/core/lsp/project"
)

const (
	goToDefinitionAction = "goToDefinition"
	clickSuffix          = "+click"
	quoteMarks           = `"'` + "`"
	notOpen              = -1
)

var importLine = regexp.MustCompile(`^\s*(import\b.*|[\w.]+\s+)?["'` + "`" + `]`)

func DefinitionModifierHeld(keymap map[string]string, msg tea.MouseMsg) bool {
	held := map[string]bool{"ctrl": msg.Ctrl, "alt": msg.Alt, "shift": msg.Shift}

	for key, action := range keymap {
		if modifier, isClick := strings.CutSuffix(key, clickSuffix); isClick && action == goToDefinitionAction && held[modifier] {
			return true
		}
	}

	return false
}

func DefinitionTarget(languages config.Languages, path string, b *buffer.Buffer, p buffer.Pos) (start, end buffer.Pos, ok bool) {
	if _, hasServer := project.ForPath(languages, path); !hasServer {
		return p, p, false
	}

	if start, end, isImport := importPathAt(b.Lines[p.Row], p); isImport {
		return start, end, true
	}

	return b.WordAt(p)
}

func importPathAt(line []rune, p buffer.Pos) (start, end buffer.Pos, ok bool) {
	if !isImportLine(string(line)) {
		return p, p, false
	}

	return quotedAt(line, p)
}

func isImportLine(text string) bool {
	return importLine.MatchString(text) || strings.Contains(text, " from ")
}

func quotedAt(line []rune, p buffer.Pos) (start, end buffer.Pos, ok bool) {
	open := notOpen

	for i, r := range line {
		switch {
		case !strings.ContainsRune(quoteMarks, r):
		case open == notOpen:
			open = i
		case r == line[open] && open < p.Col && p.Col < i:
			return buffer.Pos{Row: p.Row, Col: open + 1}, buffer.Pos{Row: p.Row, Col: i}, true
		case r == line[open]:
			open = notOpen
		}
	}

	return p, p, false
}
