package icons

import (
	"maps"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/config"
	"tie/internal/ui/theme"
)

const (
	openChevronShare = 0.5
	// T3 draws the search field's icon at 55% of the muted colour.
	searchDimming = 0.45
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
		&u.Resize, &u.Grip, &u.GutterRule,
		&u.Bullet, &u.Separator, &u.Rule, &u.Problem, &u.Clock, &u.IndentGuide,
		&u.FindPrevious, &u.FindNext, &u.Check,
		&u.Dropdown, &u.Jump,
		&u.Symbol, &u.Breadcrumb,
	} {
		*field = resolve(*field, theme.Fg)
	}
	// A square icon needs about two terminal columns to fill one row.
	u.Back = resolveWidth(u.Back, theme.Muted, 2)
	u.Palette = resolveWidth(u.Palette, theme.Muted, 2)
	u.Errors = resolveWidth(u.Errors, theme.ErrorFg, 2)
	u.Warnings = resolveWidth(u.Warnings, theme.WarnFg, 2)
	u.Copy = resolveWidth(u.Copy, theme.Muted, 2)
	u.Copied = resolveWidth(u.Copied, theme.Muted, 2)
	u.CopyHover = resolveWidth(u.CopyHover, theme.Muted, 2)
	u.TabClose = resolveWidth(u.TabClose, theme.Muted, squareCols)
	u.Restart = resolve(u.Restart, theme.Fg)
	u.Loading = resolveWidth(u.Loading, theme.Muted, squareCols)
	u.Preview = resolveWidth(u.Preview, theme.Fg, squareCols)
	u.CheckboxOn = resolveWidth(u.CheckboxOn, theme.Fg, squareCols)
	u.CheckboxOff = resolveWidth(u.CheckboxOff, theme.Muted, squareCols)
	u.Code = resolveWidth(u.Code, theme.Fg, squareCols)
	u.Branch = resolveWidth(u.Branch, theme.Muted, squareCols)
	u.Files = resolveWidth(u.Files, theme.Muted, squareCols)
	for _, link := range []*string{&u.GitHubLink, &u.FolderLink, &u.FileLink} {
		*link = resolveWidth(*link, theme.Accent, 2)
	}
	dark, _ := theme.Status.GetForeground().(lipgloss.Color)
	u.Settings = resolve(u.Settings, dark)
	u.Close = resolve(u.Close, theme.ErrorFg)
	u.Kinds = maps.Clone(u.Kinds)
	for kind, icon := range u.Kinds {
		icon.Glyph = resolve(icon.Glyph, lipgloss.Color(icon.Color))
		u.Kinds[kind] = icon
	}
}

// Only configured icon slots interpret @asset:fallback. Document text is never rewritten.
func Rounded(edge string, color lipgloss.Color) string {
	if cell := resolveWidth(table.UI.Rounded[edge], color, 1); cell != "" {
		return cell
	}

	return lipgloss.NewStyle().Background(color).Render(" ")
}

type Destination int

const (
	ExternalPage Destination = iota
	SamePage
	File
	Folder
)

// DestinationIcon shows where a link goes, in the colour of quiet text.
func DestinationIcon(d Destination) string {
	raw := map[Destination]string{ExternalPage: table.UI.ExternalLink, SamePage: table.UI.AnchorLink, File: table.UI.FileLink, Folder: table.UI.FolderLink}

	return resolveWidth(raw[d], theme.Muted, 2)
}

type ButtonState int

const (
	ButtonIdle ButtonState = iota
	ButtonHovered
	ButtonActive
)

// T3's active icon is #cacaca between muted #8e8e8e and text #f5f5f5.
const activeIconShare = 0.58

// iconButton draws an icon like T3's icon buttons: bare at rest, on the tab fill while hovered, and brighter while active.
func iconButton(spec string, state ButtonState) string {
	color := theme.Muted

	if state == ButtonActive {
		color = theme.Mix(theme.Muted, theme.Fg, activeIconShare)
	}

	style := lipgloss.NewStyle().Foreground(color)

	if state == ButtonIdle {
		return " " + navigationButton(spec, style) + " "
	}

	return Rounded("left", theme.TabFill) + navigationButton(spec, style.Background(theme.TabFill)) + Rounded("right", theme.TabFill)
}

// ViewSwitch is the Preview or Code button.
func ViewSwitch(preview bool, state ButtonState) string {
	spec := table.UI.Code
	if preview {
		spec = table.UI.Preview
	}

	return iconButton(spec, state)
}

func PaletteButton(state ButtonState) string { return iconButton(table.UI.Palette, state) }

// PaletteIcon is the palette button's icon, faint, for the palette's search field.
func PaletteIcon() string {
	return resolveWidth(table.UI.Palette, theme.Mix(theme.Muted, theme.Surface, searchDimming), squareCols)
}

// Disclosure is a folder's chevron. A closed one is as quiet as the palette icon and an open one brighter, short of the text.
// A dimmed folder, hidden or ignored, keeps its chevron as dim as its name.
func Disclosure(open, dimmed bool) string {
	switch {
	case !open:
		return resolveWidth(table.UI.Collapsed, theme.Muted, squareCols)
	case dimmed:
		return resolveWidth(table.UI.Expanded, theme.Muted, squareCols)
	default:
		return resolveWidth(table.UI.Expanded, theme.Mix(theme.Muted, theme.Fg, openChevronShare), squareCols)
	}
}

func Alert(kind string, color lipgloss.Color) string {
	return resolveWidth(table.UI.Alerts[kind], color, 2)
}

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
