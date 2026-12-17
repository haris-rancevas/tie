package statusbar

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const clockFormat = "15:04"

const (
	settingsAction    = "settings"
	paletteAction     = "palette"
	nextErrorAction   = "nextError"
	nextWarningAction = "nextWarning"
	lineEndingAction  = "toggleLineEnding"
	copyPathAction    = "copyFilePath"
	copyBranchAction  = "copyBranch"
	serverAction      = "explainServer"
)

func settings() segment {
	return button(icons.UI().Settings, settingsAction, theme.Status)
}

func palette() segment {
	return button(icons.Label(icons.UI().Palette, "palette"), paletteAction, theme.StatusMuted)
}

func clock(now time.Time) segment {
	return plain(icons.Label(icons.UI().Clock, now.Format(clockFormat)))
}

func branch(name string, ahead, behind, changed int) segment {
	if name == "" {
		return segment{}
	}

	var counts []part

	for _, count := range []struct {
		glyph, gitColor string
		n               int
	}{{icons.UI().Ahead, "added", ahead}, {icons.UI().Behind, "", behind}} {
		if count.n > 0 {
			counts = append(counts, part{Text: " "}, part{Text: icons.Label(count.glyph, fmt.Sprint(count.n)), Color: gitColor(count.gitColor)})
		}
	}

	if changed > 0 {
		counts = append(counts, part{Text: " " + icons.UI().ChangesSeparator + " "}, part{Text: changedFiles(changed)})
	}

	item := copyable(icons.UI().Branch, []part{{Text: name, Link: true}}, copyBranchAction, counts...)
	item.Shrink = func(overflow int) segment {
		if changed > 0 {
			return branch(name, ahead, behind, 0)
		}

		if squeezed, ok := squeeze(name, overflow); ok {
			return branch(squeezed, ahead, behind, changed)
		}

		if len(counts) > 0 {
			return branch(name, 0, 0, 0)
		}

		return segment{}
	}

	return item
}

func changedFiles(n int) string {
	if n == 1 {
		return "1 changed file"
	}

	return fmt.Sprintf("%d changed files", n)
}

func gitColor(status string) lipgloss.TerminalColor {
	if status == "" {
		return theme.Accent
	}

	style, _ := theme.GitStatus(status)

	return style.GetForeground()
}

func copyable(glyph string, name []part, action string, after ...part) segment {
	var parts []part
	if glyph != "" {
		parts = append(parts, part{Text: glyph + " ", Hovered: icons.UI().Copy + " "})
	}
	parts = append(parts, name...)
	var text strings.Builder

	for _, p := range parts {
		text.WriteString(p.Text)
	}

	reach := lipgloss.Width(text.String())

	for _, p := range after {
		text.WriteString(p.Text)
	}

	item := button(text.String(), action, dim())
	item.Parts = append(parts, after...)

	if len(after) > 0 {
		item.Reach = reach
	}

	return item
}
