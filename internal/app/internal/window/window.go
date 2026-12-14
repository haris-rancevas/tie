package window

import (
	"tie/config"
	"tie/internal/app/workspace"
	"tie/internal/feature/explorer"
	"tie/internal/feature/menubar"
	"tie/internal/feature/palette"
	"tie/internal/feature/settings"
	"tie/internal/ui"
	"tie/internal/ui/confirm"
	"tie/internal/ui/icons"
	"tie/internal/ui/media"
	"tie/internal/ui/menu"
	"tie/internal/ui/prompt"
	"tie/internal/ui/toast"
)

type Clipboard interface {
	ReadAll() (string, error)
	WriteAll(string) error
}

type Window struct {
	GitBranch                       string
	GitAhead, GitBehind, GitChanged int
	Docs                            *workspace.Workspace
	Root                            string
	Tree                            *explorer.Model
	Focus                           focus
	Panes                           paneSet

	Status  string
	Clip    Clipboard
	W, H    int
	MenuBar menubar.Model

	Pointer      string
	pointerNames map[string]string
	plainGlyphs  func(string) string
	Toast        toast.Toast
	Cfg          *config.Config
	Settings     *settings.Model
	Menu         *menu.Model
	Palette      *palette.Model
	MediaFiles   bool

	Prompt  *prompt.Model
	Version string
	Confirm *confirm.Dialog
}

func (m *Window) UsePlainGlyphs() { m.plainGlyphs = icons.PlainGlyphs(m.Cfg.PlainGlyphs) }

func New(root string, clip Clipboard, cfg *config.Config) *Window {
	ui.Configure(cfg)
	media.SetQuality(cfg.Settings.MediaQuality)

	m := &Window{
		Root:       root,
		Clip:       clip,
		Cfg:        cfg,
		MenuBar:    menubar.New(menuTitles(cfg)),
		MediaFiles: media.ShowsMediaFiles(),
	}

	m.Tree = explorer.New(root, cfg, SidebarPadding, func() bool { return m.Focus == FocusTree })
	m.Docs = workspace.New(root, cfg, func() string { return m.Panes.Switcher.View() })
	m.Panes = newPaneSet(m)

	return m
}

func menuTitles(cfg *config.Config) []string {
	titles := make([]string, len(cfg.Menus.MenuBar))

	for i, menu := range cfg.Menus.MenuBar {
		titles[i] = menu.Title
	}

	return titles
}

func (m *Window) ClearHover() { m.Docs.Assist.ClearHover() }
