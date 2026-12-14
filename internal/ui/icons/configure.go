package icons

import (
	"maps"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
	"tie/internal/ui/theme"
)

type Draw func(name, color string, cols int) string

var draw Draw
var resolvedUI config.UIIcons

func Configure(cfg config.Icons) { ConfigureWith(cfg, nil) }

func ConfigureWith(cfg config.Icons, render Draw) {
	table, draw = cfg, render
	resolvedUI = cfg.UI
	u := &resolvedUI
	for _, field := range []*string{
		&u.Files, &u.Resize, &u.Grip, &u.Running, &u.GutterRule,
		&u.Bullet, &u.Separator, &u.Rule, &u.Problem, &u.Clock, &u.Branch, &u.TabClose,
		&u.FindPrevious, &u.FindNext, &u.Check, &u.Unchecked, &u.Preview, &u.Code,
		&u.Dropdown, &u.Copy, &u.Restart, &u.Loading, &u.PreviewTab, &u.Jump,
		&u.Symbol, &u.Ahead, &u.Behind, &u.Changed, &u.Collapsed, &u.Expanded,
	} {
		*field = resolve(*field, theme.Fg)
	}
	// A square icon needs about two terminal columns to fill one row.
	u.Back = resolveWidth(u.Back, theme.Muted, 2)
	u.Palette = resolveWidth(u.Palette, theme.Muted, 2)
	u.Errors = resolveWidth(u.Errors, theme.ErrorFg, 2)
	u.Warnings = resolveWidth(u.Warnings, theme.WarnFg, 2)
	dark, _ := theme.Status.GetForeground().(lipgloss.Color)
	u.Settings = resolve(u.Settings, dark)
	u.Close = resolve(u.Close, theme.ErrorFg)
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
	return resolveWidth(glyph, color, 1)
}

func resolveWidth(glyph string, color lipgloss.Color, cols int) string {
	name, fallback, ok := strings.Cut(glyph, ":")
	if !ok || !strings.HasPrefix(name, "@") {
		return glyph
	}
	if draw != nil {
		if cell := draw(name[1:], string(color), cols); cell != "" {
			return cell
		}
	}
	return fallback
}
