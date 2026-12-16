package badge

import (
	"net/url"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

const badgeLabelColor = "#555555"

var shieldsColors = map[string]string{
	"brightgreen": "#44cc11", "green": "#97ca00", "yellow": "#dfb317", "yellowgreen": "#a4a61d", "orange": "#fe7d37",
	"red": "#e05d44", "blue": "#007ec6", "lightgrey": "#9f9f9f", "grey": "#555555", "gray": "#555555", "success": "#44cc11",
	"important": "#fe7d37", "critical": "#e05d44", "informational": "#007ec6", "inactive": "#9f9f9f",
}

const (
	badgeTextColor = "#ffffff"
	fadedShare     = 0.35
)

func Render(src, alt string) string { return render(src, alt, func(c string) string { return c }) }

// Faded is the badge seen through the page, to show it can be clicked.
func Faded(src, alt string, page lipgloss.Color) string {
	return render(src, alt, func(c string) string { return mix(c, string(page), fadedShare) })
}

func render(src, alt string, tint func(string) string) string {
	label, message, color := shieldsBadge(src)

	if label == "" && message == "" {
		return pill("", alt, badgeLabelColor, tint)
	}

	return pill(label, message, color, tint)
}

func mix(color, over string, share float64) string {
	return string(theme.Mix(lipgloss.Color(color), lipgloss.Color(over), share))
}

func shieldsBadge(src string) (label, message, color string) {
	address, err := url.Parse(src)

	if err != nil || !strings.HasSuffix(address.Host, "shields.io") || !strings.HasPrefix(address.Path, "/badge/") {
		return "", "", ""
	}

	fields := splitShields(strings.TrimPrefix(address.EscapedPath(), "/badge/"))

	switch len(fields) {
	case 3:
		label, message, color = fields[0], fields[1], fields[2]
	case 2:
		message, color = fields[0], fields[1]
	}

	if named, ok := shieldsColors[color]; ok {
		color = named
	} else if color != "" && !strings.HasPrefix(color, "#") {
		color = "#" + color
	}

	return label, message, color
}

func splitShields(path string) []string {
	path = strings.NewReplacer("--", "\x00", "__", "\x01").Replace(path)
	fields := strings.Split(path, "-")

	for i, field := range fields {
		field = strings.NewReplacer("\x00", "-", "\x01", "_", "_", " ").Replace(field)
		fields[i], _ = url.PathUnescape(field)
	}

	return fields
}

func pill(label, message, color string, tint func(string) string) string {
	text := lipgloss.NewStyle().Foreground(lipgloss.Color(tint(badgeTextColor)))
	main, labelColor := lipgloss.Color(tint(color)), lipgloss.Color(tint(badgeLabelColor))
	right := icons.Rounded("badgeRight", main)

	if label == "" {
		return icons.Rounded("badgeLeft", main) + text.Background(main).Render(message) + right
	}

	split := lipgloss.NewStyle().Background(main).Render(icons.Rounded("split", labelColor))

	return icons.Rounded("badgeLeft", labelColor) + text.Background(labelColor).Render(label) +
		split + text.Background(main).Render(message) + right
}
