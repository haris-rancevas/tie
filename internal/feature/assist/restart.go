package assist

import (
	"strings"

	"tie/config"
	"tie/internal/ui/icons"
)

const labelGap = " "

func RestartItems(items []config.MenuItem, server string) []config.MenuItem {
	named := make([]config.MenuItem, 0, len(items))

	for _, item := range items {
		item.Label = strings.Join([]string{icons.UI().Restart, item.Label, server}, labelGap)
		named = append(named, item)
	}

	return named
}
