package settings

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"

	"ide/config"
	"ide/internal/theme"
)

const width = 48

type Dialog struct {
	form  *huh.Form
	draft config.Settings
	done  bool
	saved bool
}

func New(current config.Settings, syntaxThemes []string) *Dialog {
	d := &Dialog{draft: current}
	d.form = huh.NewForm(huh.NewGroup(
		huh.NewSelect[int]().Title("Tab width").Options(intOptions(current.TabWidth, 2, 4, 8)...).Value(&d.draft.TabWidth).Inline(true),
		huh.NewSelect[int]().Title("Sidebar width").Options(intOptions(current.SidebarWidth, 20, 25, 30, 35, 40)...).Value(&d.draft.SidebarWidth).Inline(true),
		huh.NewSelect[string]().Title("Syntax theme").Options(huh.NewOptions(syntaxThemes...)...).Value(&d.draft.SyntaxTheme).Inline(true),
		huh.NewSelect[int]().Title("Hover delay").Options(msOptions(current.HoverDelayMs, 200, 400, 700, 1000)...).Value(&d.draft.HoverDelayMs).Inline(true),
		huh.NewConfirm().Title("Show hidden files").Value(&d.draft.ShowHiddenFiles),
	)).WithWidth(width).WithShowHelp(true).WithTheme(huh.ThemeCharm())
	return d
}

func intOptions(current int, choices ...int) []huh.Option[int] {
	return withCurrent(current, choices, func(n int) string { return fmt.Sprint(n) })
}

func msOptions(current int, choices ...int) []huh.Option[int] {
	return withCurrent(current, choices, func(n int) string { return fmt.Sprintf("%d ms", n) })
}

func withCurrent(current int, choices []int, label func(int) string) []huh.Option[int] {
	options := huh.NewOptions[int]()
	seen := false
	for _, c := range choices {
		options = append(options, huh.NewOption(label(c), c))
		seen = seen || c == current
	}
	if !seen {
		options = append(options, huh.NewOption(label(current), current))
	}
	return options
}

func (d *Dialog) Init() tea.Cmd { return d.form.Init() }

func (d *Dialog) Update(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyMsg); ok && key.Type == tea.KeyEsc {
		d.done = true
		return nil
	}
	model, cmd := d.form.Update(msg)
	d.form = model.(*huh.Form)
	d.done = d.form.State != huh.StateNormal
	d.saved = d.form.State == huh.StateCompleted
	return cmd
}

func (d *Dialog) Done() bool              { return d.done }
func (d *Dialog) Saved() bool             { return d.saved }
func (d *Dialog) Result() config.Settings { return d.draft }

var frame = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)

func (d *Dialog) View() string {
	title := lipgloss.NewStyle().Bold(true).Foreground(theme.Accent).Render("Settings")
	return frame.BorderForeground(theme.Accent).Render(title + "\n\n" + d.form.View())
}
