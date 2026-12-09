package app

import (
	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/feature/explorer"
	"tie/internal/feature/preview"
	"tie/internal/ui/menu"
	"tie/internal/ui/prompt"
)

const (
	toggleLineEndingAction = "toggleLineEnding"
	togglePreviewAction    = "togglePreview"
	noPendingConfirmation  = ""
	settingsAction         = "settings"
	paletteAction          = "palette"
)

func (m *Model) openMenu(items []config.MenuItem, shortcuts map[string]string, target string, x, y int) {
	m.explorerTarget = target
	m.menu = menu.New(items, shortcuts, x, y)
	m.menu.SetChecked(m.menuToggles())
	m.menu.X = max(0, min(x, m.w-m.menu.Width()))
	m.menu.Y = max(0, min(y, m.statusBarY()-m.menu.Height()))
}

func (m *Model) menuKey(msg tea.KeyMsg) tea.Cmd {
	return m.closeMenuIfDone(m.menu.Key(msg))
}

func (m *Model) menuMouse(msg tea.MouseMsg) tea.Cmd {
	return m.closeMenuIfDone(m.menu.Mouse(msg))
}

func (m *Model) closeMenuIfDone(action string, done bool) tea.Cmd {
	if !done {
		return nil
	}

	if m.menu.IsToggle(action) {
		cmd := m.runAction(action)
		m.menu.SetChecked(m.menuToggles())

		return cmd
	}

	m.menu = nil
	m.menuBar.Close()

	return m.runAction(action)
}

func (m *Model) menuToggles() map[string]bool {
	toggles := map[string]bool{toggleHiddenAction: m.cfg.Settings.ShowHiddenFiles}

	if e := m.activeEditor(); e != nil {
		toggles[toggleLineEndingAction] = e.Buf.UsesCRLF()
	}

	if e := m.activeEditor(); e != nil && preview.Supports(e.Path) {
		toggles[togglePreviewAction] = m.preview(e) != nil
	}

	return toggles
}

func (m *Model) runAction(action string) tea.Cmd {
	if action == toggleHiddenAction {
		m.toggleHiddenFiles()

		return nil
	}

	if explorer.Runs(action) {
		return m.routeExplorer(m.tree.Update(explorer.Run{Action: action, Target: m.explorerTarget}))
	}

	if command, ok := commands[action]; ok {
		return command(m, m.activeEditor(), noPendingConfirmation)
	}

	return m.runEditorAction(action)
}

func (m *Model) runEditorAction(action string) tea.Cmd {
	if e := m.activeEditor(); e != nil {
		e.Run(action)
	}

	return nil
}

func (m *Model) ask(title, initial string, apply func(value string) tea.Cmd) {
	m.prompt, m.applyPrompt = prompt.New(title, initial), apply
}

func (m *Model) promptKey(msg tea.KeyMsg) tea.Cmd {
	value, submitted := m.prompt.Update(msg)

	if !m.prompt.Done() {
		return nil
	}

	apply := m.applyPrompt
	m.prompt, m.applyPrompt = nil, nil

	if !submitted {
		return nil
	}

	return apply(value)
}
