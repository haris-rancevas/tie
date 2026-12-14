package assist

import (
	"tie/config"
	"tie/internal/ui/icons"
)

func RestartItems(items []config.MenuItem, server string) []config.MenuItem {
	named := make([]config.MenuItem, 0, len(items))

	for _, item := range items {
		item.Label = icons.Label(icons.UI().Restart, item.Label+" "+server)
		named = append(named, item)
	}

	return named
}
