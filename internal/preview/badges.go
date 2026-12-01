package preview

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const badgeLabelColor = "#555555"

var (
	webImage   = regexp.MustCompile(`(?i)(?:<a\b[^>]*>\s*)?<img\b[^>]*\bsrc="(https?://[^"]+)"[^>]*>(?:\s*</a>)?|!\[([^\]]*)\]\((https?://[^)\s]+)[^)]*\)`)
	imageAlt   = regexp.MustCompile(`(?i)\balt="([^"]*)"`)
	badgeToken = regexp.MustCompile(`⟦(\d+)⟧`)
)

var shieldsColors = map[string]string{
	"brightgreen": "#44cc11", "green": "#97ca00", "yellow": "#dfb317", "yellowgreen": "#a4a61d", "orange": "#fe7d37",
	"red": "#e05d44", "blue": "#007ec6", "lightgrey": "#9f9f9f", "grey": "#555555", "gray": "#555555", "success": "#44cc11",
	"important": "#fe7d37", "critical": "#e05d44", "informational": "#007ec6", "inactive": "#9f9f9f",
}

// Glamour would print badge markup as text, so web images become tokens it leaves alone,
// and the tokens become coloured labels once it has rendered.
func badgesToTokens(source string) (string, []string) {
	var badges []string
	lines := strings.Split(source, "\n")
	inFence := false
	for i, line := range lines {
		inFence = inFence != fenceLine.MatchString(line)
		if inFence || fenceLine.MatchString(line) {
			continue
		}
		lines[i] = webImage.ReplaceAllStringFunc(line, func(image string) string {
			badges = append(badges, badge(image))
			return fmt.Sprintf("⟦%d⟧", len(badges)-1)
		})
	}
	return strings.Join(lines, "\n"), badges
}

func tokensToBadges(text string, badges []string) string {
	return badgeToken.ReplaceAllStringFunc(text, func(token string) string {
		var index int
		fmt.Sscanf(token, "⟦%d⟧", &index)
		if index < len(badges) {
			return badges[index]
		}
		return ""
	})
}

func badge(image string) string {
	parts := webImage.FindStringSubmatch(image)
	src, alt := parts[1], parts[2]
	if src == "" {
		src = parts[3]
	} else if match := imageAlt.FindStringSubmatch(image); match != nil {
		alt = match[1]
	}
	label, message, color := shieldsBadge(src)
	if label == "" && message == "" {
		return pill("", alt, badgeLabelColor)
	}
	return pill(label, message, color)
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

// shields.io writes a literal dash as "--", an underscore as "__" and a space as "_" or %20.
func splitShields(path string) []string {
	path = strings.NewReplacer("--", "\x00", "__", "\x01").Replace(path)
	fields := strings.Split(path, "-")
	for i, field := range fields {
		field = strings.NewReplacer("\x00", "-", "\x01", "_", "_", " ").Replace(field)
		fields[i], _ = url.PathUnescape(field)
	}
	return fields
}

func pill(label, message, color string) string {
	text := lipgloss.NewStyle().Foreground(lipgloss.Color("#ffffff"))
	if label == "" {
		return text.Background(lipgloss.Color(color)).Render(" " + message + " ")
	}
	return text.Background(lipgloss.Color(badgeLabelColor)).Render(" "+label+" ") +
		text.Background(lipgloss.Color(color)).Render(" "+message+" ")
}
