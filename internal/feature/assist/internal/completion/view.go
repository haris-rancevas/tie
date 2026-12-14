package completion

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/core/lsp"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func showKinds() bool {
	u := icons.UI()
	return len(u.Kinds) != 0 || u.Symbol != ""
}

func LabelInset() int {
	const borderAndPadding = 2
	if showKinds() {
		return borderAndPadding + 2
	}
	return borderAndPadding
}

const (
	minDocsWidth = 24
	docsFrame    = 4
)

func Docs(text string, width int) string {
	if text == "" || width < minDocsWidth {
		return ""
	}

	return box().Width(min(lipgloss.Width(text)+docsFrame, width) - 2).Render(text)
}

func RowSaysItAll(item lsp.CompletionItem) bool {
	return item.Documentation == "" && !strings.Contains(item.Detail, "\n") && lipgloss.Width(item.Detail) <= maxDetail
}

func box() lipgloss.Style { return theme.Modal().Padding(0, 1) }

func (m *Model) View() string {
	visible := m.shown[m.top:min(len(m.shown), m.top+maxRows)]
	labelWidth, detailWidth := 0, 0

	for _, e := range visible {
		labelWidth = max(labelWidth, min(maxLabel, lipgloss.Width(e.Label)))
		detailWidth = max(detailWidth, min(maxDetail, lipgloss.Width(detailOf(e.CompletionItem))))
	}

	thumb := scrollThumb(len(m.shown), m.top)
	rows := make([]string, len(visible))
	withKinds := showKinds()

	for i, e := range visible {
		row := lipgloss.NewStyle()

		if m.top+i == m.cursor {
			row = row.Background(theme.SelBg)
		}

		prefix := ""
		if withKinds {
			icon := kindIcon(e.Kind)
			prefix = row.Foreground(icon.Color).Width(2).Render(icon.Glyph)
		}
		cells := []string{
			prefix,
			row.Width(labelWidth).Render(highlight(ansi.Truncate(e.Label, maxLabel, labelOverrun), e.matched, row)),
			row.Render(columnGap),
			row.Foreground(theme.Muted).Width(detailWidth).Render(ansi.Truncate(detailOf(e.CompletionItem), maxDetail, labelOverrun)),
		}

		if thumb != nil {
			cells = append(cells, " "+thumb(i))
		}

		rows[i] = strings.Join(cells, "")
	}

	return box().Render(strings.Join(rows, "\n"))
}

func scrollThumb(total, top int) func(row int) string {
	if total <= maxRows {
		return nil
	}

	size := max(1, maxRows*maxRows/total)
	start := min(maxRows-size, top*maxRows/total)

	return func(row int) string {
		if row >= start && row < start+size {
			return lipgloss.NewStyle().Foreground(theme.Muted).Render(icons.UI().Grip)
		}

		return " "
	}
}

func detailOf(item lsp.CompletionItem) string {
	if detail, _, _ := strings.Cut(item.Detail, "\n"); detail != "" {
		return detail
	}

	return item.Kind
}

func kindIcon(kind string) icons.Icon {
	if icon, known := icons.UI().Kinds[kind]; known {
		return icons.Icon{Glyph: icon.Glyph, Color: lipgloss.Color(icon.Color)}
	}

	return icons.Icon{Glyph: icons.UI().Symbol, Color: theme.Muted}
}

func highlight(label string, matched []int, row lipgloss.Style) string {
	hit := row.Foreground(theme.Accent).Bold(true)
	var out strings.Builder

	for i, r := range []rune(label) {
		if slices.Contains(matched, i) {
			out.WriteString(hit.Render(string(r)))
		} else {
			out.WriteString(row.Render(string(r)))
		}
	}

	return out.String()
}
