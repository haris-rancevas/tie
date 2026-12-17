package routing

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/documents"
	"tie/internal/app/internal/window"
	"tie/internal/core/diag"
	"tie/internal/feature/editor"
	"tie/internal/feature/find"
)

type command func(*Model, string) tea.Cmd

func global(run func(*Model) tea.Cmd) command {
	return func(m *Model, _ string) tea.Cmd { return run(m) }
}

func withEditor(run func(*Model, *editor.Model) tea.Cmd) command {
	return func(m *Model, _ string) tea.Cmd {
		e := m.Docs.Current()

		if e == nil {
			return nil
		}

		return run(m, e)
	}
}

var commands = map[string]command{
	"installServer": global((*Model).installServer),
	"installUpdate": global((*Model).installUpdate),
	"openMediaExternally": global(func(m *Model) tea.Cmd {
		m.Session.OpenMediaExternally()

		return nil
	}),
	"quit":              global(func(m *Model) tea.Cmd { return m.Session.Quit() }),
	"saveAndQuit":       global(func(m *Model) tea.Cmd { return m.Session.SaveAndQuit() }),
	"quitWithoutSaving": func(*Model, string) tea.Cmd { return tea.Quit },
	settingsAction:      global((*Model).OpenSettings),
	paletteAction:       func(m *Model, _ string) tea.Cmd { return m.openPalette("") },
	documents.CopyBranchAction: func(m *Model, _ string) tea.Cmd {
		return m.Session.CopyFromFooter(documents.CopiedBranch, m.GitBranch, documents.CopyBranchAction)
	},
	"closeTab": func(m *Model, pending string) tea.Cmd {
		if m.Docs.Current() != nil {
			m.Session.CloseTab(m.Docs.Tabs.Index(), pending)
		}

		return nil
	},
	"explainServer":  withEditor((*Model).explainServer),
	"restartServer":  withEditor((*Model).restartServer),
	"addServer":      withEditor((*Model).addServer),
	"editLanguages":  global((*Model).editLanguages),
	"save":           withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.Session.Save(e) }),
	"hover":          withEditor((*Model).hoverCursor),
	"showDiff":       withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.Session.ShowDiff(e) }),
	"toggleComment":  withEditor((*Model).toggleComment),
	"find":           withEditor((*Model).openFind),
	"complete":       withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.Docs.Assist.OpenSuggestions(e) }),
	"goToLine":       withEditor(func(m *Model, _ *editor.Model) tea.Cmd { return m.openPalette(":") }),
	"goToDefinition": withEditor(func(m *Model, e *editor.Model) tea.Cmd { return m.definition(e, e.Buf.Cursor) }),
	documents.CopyFilePathAction: withEditor(func(m *Model, e *editor.Model) tea.Cmd {
		return m.Session.CopyFromFooter(documents.CopiedRelativePath, m.Docs.Rel(e.Path), documents.CopyFilePathAction)
	}),
	"toggleTree":           edit(func(m *Model, _ *editor.Model) { m.ToggleTreeFocus() }),
	"nextTab":              edit(func(m *Model, _ *editor.Model) { m.Docs.Tabs.Next() }),
	"copy":                 edit(func(m *Model, e *editor.Model) { m.Session.Copy(e, false) }),
	"cut":                  edit(func(m *Model, e *editor.Model) { m.Session.Copy(e, true) }),
	"paste":                edit(func(m *Model, e *editor.Model) { m.Session.Paste(e) }),
	"nextDiagnostic":       edit(func(_ *Model, e *editor.Model) { e.NextDiagnostic() }),
	"nextError":            edit(func(_ *Model, e *editor.Model) { e.NextOf(diag.SevError) }),
	"nextWarning":          edit(func(_ *Model, e *editor.Model) { e.NextOf(diag.SevWarning) }),
	toggleLineEndingAction: edit(func(_ *Model, e *editor.Model) { e.Buf.SetCRLF(!e.Buf.UsesCRLF()) }),
	togglePreviewAction:    edit(func(m *Model, e *editor.Model) { m.Docs.Previews.Toggle(e) }),
}

func edit(apply func(*Model, *editor.Model)) command {
	return withEditor(func(m *Model, e *editor.Model) tea.Cmd {
		apply(m, e)

		return nil
	})
}

func (m *Model) openFind(e *editor.Model) tea.Cmd {
	m.Focus = window.FocusFind
	query := e.Buf.SelectedText()
	e.HighlightMatches(query)
	m.Panes.Find.Update(find.Open{Query: query})

	return nil
}

var actionsOverSettings = map[string]bool{settingsAction: true, "quit": true, paletteAction: true}

func (m *Model) toggleComment(e *editor.Model) tea.Cmd {
	if prefix, known := m.Cfg.Languages.Comments[filepath.Ext(e.Path)]; known {
		e.Buf.ToggleComment(prefix)
	}

	return nil
}

func (m *Model) shortcut(key, pending string) (tea.Cmd, bool) {
	action := m.Cfg.Keymap.Global[key]
	run := commands[action]

	if run == nil || m.Settings != nil && !actionsOverSettings[action] {
		return nil, false
	}

	m.Docs.Assist.Dismiss()

	return run(m, pending), true
}

func (m *Model) execute(action string) tea.Cmd {
	if run := commands[action]; run != nil {
		return run(m, noPendingConfirmation)
	}

	if e := m.Docs.Current(); e != nil {
		e.Run(action)
	}

	return nil
}
