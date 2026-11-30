package statusbar

import (
	"fmt"
	"time"

	"ide/internal/editor"
	"ide/internal/icons"
	"ide/internal/theme"
)

const clockFormat = "15:04"

const (
	settingsAction       = "settings"
	paletteAction        = "palette"
	nextDiagnosticAction = "nextDiagnostic"
	lineEndingAction     = "toggleLineEnding"
	copyPathAction       = "copyFilePath"
)

func Settings() Segment {
	return Clickable(icons.UI().Settings, settingsAction, theme.Status)
}

func Palette() Segment {
	return Clickable(icons.Label(icons.UI().Palette, "Palette"), paletteAction, theme.StatusMuted)
}

func Clock(now time.Time) Segment {
	return Plain(icons.Label(icons.UI().Clock, now.Format(clockFormat)))
}

func Branch(name string) Segment {
	if name == "" {
		return Segment{}
	}
	return Plain(icons.Label(icons.UI().Branch, name))
}

func File(e *editor.Model, relativePath string) Segment {
	text := icons.Label(icons.For(e.Path, false, false).Glyph, relativePath) + editor.UnsavedMark(e.Buf.Dirty) + readOnlyMark(e.Buf.ReadOnly)
	segment := Clickable(text, copyPathAction, Plain("").Style)
	segment.HoverIcon = icons.UI().Copy
	return segment
}

func readOnlyMark(readOnly bool) string {
	if readOnly {
		return " [RO]"
	}
	return ""
}

func Cursor(e *editor.Model) Segment {
	c := e.Buf.Cursor
	return Plain(fmt.Sprintf("Ln %d, Col %d", c.Row+1, c.Col+1))
}

func Diagnostics(e *editor.Model) Segment {
	errors, warnings := e.ProblemCounts()
	if errors+warnings == 0 {
		return Segment{}
	}
	text := icons.Label(icons.UI().Errors, fmt.Sprint(errors)) + " " + icons.Label(icons.UI().Warnings, fmt.Sprint(warnings))
	return Clickable(text, nextDiagnosticAction, theme.StatusMuted)
}

func LineEnding(e *editor.Model) Segment {
	label := "LF"
	if e.Buf.UsesCRLF() {
		label = "CRLF"
	}
	return Clickable(label, lineEndingAction, theme.StatusMuted)
}

func Language(e *editor.Model) Segment { return Plain(e.Language()) }

func Encoding(*editor.Model) Segment { return Plain("UTF-8") }

func ForEditor(active func() *editor.Model, segment func(*editor.Model) Segment) Source {
	return func() Segment {
		if e := active(); e != nil {
			return segment(e)
		}
		return Segment{}
	}
}
