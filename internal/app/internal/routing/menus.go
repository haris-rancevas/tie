package routing

import (
	"maps"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"tie/config"
	"tie/internal/app/internal/window"
	"tie/internal/feature/breadcrumbs"
	"tie/internal/feature/explorer"
	"tie/internal/feature/menubar"
	"tie/internal/feature/preview"
	"tie/internal/ui"
	"tie/internal/ui/menu"
	"tie/internal/ui/prompt"
)

const (
	toggleLineEndingAction = "toggleLineEnding"
	togglePreviewAction    = "togglePreview"
	settingsAction         = "settings"
	paletteAction          = "palette"
	toggleHiddenAction     = "toggleHidden"
	toggleIgnoredAction    = "toggleIgnored"
)

func (m *Model) menuKey(msg tea.KeyMsg) tea.Cmd {
	return m.closeMenuIfDone(m.Menu.Key(msg))
}

func (m *Model) menuMouse(msg tea.MouseMsg) tea.Cmd {
	return m.closeMenuIfDone(m.Menu.Mouse(msg))
}

func (m *Model) closeMenuIfDone(action string, done bool) tea.Cmd {
	if !done {
		return nil
	}

	if m.Menu.IsToggle(action) {
		cmd := m.RunAction(action)
		m.Menu.SetChecked(m.menuToggles())

		return cmd
	}

	if path, isFolder, ok := breadcrumbs.Chosen(action); ok && isFolder {
		m.browse(path, m.Menu.X, m.Menu.Y)

		return nil
	} else if ok {
		m.Menu = nil

		return m.Session.OpenFile(path, true)
	}

	m.Menu = nil
	m.MenuBar.Update(menubar.Closed{})

	return m.RunAction(action)
}

func (m *Model) browse(folder string, x, y int) {
	items := breadcrumbs.Contents(m.Root, folder, m.Session.SkipInPalette)

	if len(items) == 0 {
		return
	}

	m.openMenu(items, nil, explorer.Selected, x, y)
	m.Menu.SetMaxRows(m.StatusBarY() - y - menu.FrameRows)
	m.Menu.Y = y
	m.CrumbMenu = m.Menu

	if e := m.Docs.Current(); e != nil {
		m.Menu.SetCursor(breadcrumbs.Index(items, e.Path))
	}
}

func (m *Model) RunAction(action string) tea.Cmd {
	if action == toggleHiddenAction {
		m.toggleHiddenFiles()

		return nil
	}

	if action == toggleIgnoredAction {
		m.toggleIgnoredFiles()

		return nil
	}

	if explorer.Runs(action) {
		reply := m.Tree.Update(explorer.Run{Action: action, Target: m.explorerTarget})

		return m.handle(m.Tree, reply)
	}

	return m.execute(action)
}

func (m *Model) ask(title, initial string, apply func(value string) tea.Cmd) {
	m.Prompt, m.applyPrompt = prompt.New(title, initial), apply
}

func (m *Model) promptKey(msg tea.KeyMsg) tea.Cmd {
	value, submitted := m.Prompt.Update(msg)

	if !m.Prompt.Done() {
		return nil
	}

	apply := m.applyPrompt
	m.Prompt, m.applyPrompt = nil, nil

	if !submitted {
		return nil
	}

	return apply(value)
}

func (m *Model) openMenuBar(i, x int) {
	m.openMenu(m.Cfg.Menus.MenuBar[i].Items, shortcuts(m.Cfg.Keymap.Global, m.Cfg.Keymap.Editor), explorer.Selected, x, window.MenuBarHeight)
}

func (m *Model) isMenuBarClick(msg tea.MouseMsg) bool {
	return msg.Y < window.MenuBarHeight && ui.IsLeftClick(msg)
}

func shortcuts(keymaps ...map[string]string) map[string]string {
	shortcuts := map[string]string{}

	for i := len(keymaps) - 1; i >= 0; i-- {
		keys := slices.Sorted(maps.Keys(keymaps[i]))
		slices.Reverse(keys)

		for _, key := range keys {
			shortcuts[keymaps[i][key]] = key
		}
	}

	return shortcuts
}

func (m *Model) openMenu(items []config.MenuItem, shortcuts map[string]string, target string, x, y int) {
	m.explorerTarget = target
	m.Menu = menu.New(items, shortcuts, x, y)
	m.Menu.SetChecked(m.menuToggles())
	m.Menu.X = max(0, min(x, m.W-m.Menu.Width()))
	m.Menu.Y = max(0, min(y, m.StatusBarY()-m.Menu.Height()))
}

func (m *Model) menuToggles() map[string]bool {
	toggles := map[string]bool{toggleHiddenAction: m.Cfg.Settings.ShowHiddenFiles, toggleIgnoredAction: m.Cfg.Settings.ShowIgnored}

	if e := m.Docs.Current(); e != nil {
		toggles[toggleLineEndingAction] = e.Buf.UsesCRLF()

		if preview.Supports(e.Path) {
			toggles[togglePreviewAction] = m.Docs.Previews.For(e) != nil
		}
	}

	return toggles
}
