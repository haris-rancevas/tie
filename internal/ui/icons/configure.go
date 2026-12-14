package icons

import (
	"maps"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
	"tie/internal/ui/theme"
)

type Draw func(name, color string) string

var draw Draw

func Configure(cfg config.Icons) { ConfigureWith(cfg, nil) }

func ConfigureWith(cfg config.Icons, render Draw) {
	table, draw = cfg, render
	u := &table.UI
	for _, field := range []*string{
		&u.Files, &u.Palette, &u.Resize, &u.Grip, &u.Running, &u.GutterRule,
		&u.Bullet, &u.Separator, &u.Rule, &u.Problem, &u.Clock, &u.Branch, &u.TabClose,
		&u.FindPrevious, &u.FindNext, &u.Check, &u.Unchecked, &u.Preview, &u.Code,
		&u.Back, &u.Dropdown, &u.Copy, &u.Restart, &u.Loading, &u.PreviewTab, &u.Jump,
		&u.Symbol, &u.Ahead, &u.Behind, &u.Changed, &u.Collapsed, &u.Expanded,
	} {
		*field = resolve(*field, theme.Fg)
	}
	dark, _ := theme.Status.GetForeground().(lipgloss.Color)
	u.Settings = resolve(u.Settings, dark)
	u.Close = resolve(u.Close, theme.ErrorFg)
	u.Errors = resolve(u.Errors, theme.ErrorFg)
	u.Warnings = resolve(u.Warnings, theme.WarnFg)
	u.Alerts = maps.Clone(u.Alerts)
	for kind, glyph := range u.Alerts {
		u.Alerts[kind] = resolve(glyph, theme.Fg)
	}
	u.Kinds = maps.Clone(u.Kinds)
	for kind, icon := range u.Kinds {
		icon.Glyph = resolve(icon.Glyph, lipgloss.Color(icon.Color))
		u.Kinds[kind] = icon
	}
}

// Only configured icon slots interpret @asset:fallback. Document text is never rewritten.
func resolve(glyph string, color lipgloss.Color) string {
	name, fallback, ok := strings.Cut(glyph, ":")
	if !ok || !strings.HasPrefix(name, "@") {
		return glyph
	}
	if draw != nil {
		if cell := draw(name[1:], string(color)); cell != "" {
			return cell
		}
	}
	return fallback
}
