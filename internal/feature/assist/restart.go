package assist

import (
	"tie/config"
	"tie/internal/ui/icons"
)

func RestartItems(items []config.MenuItem) []config.MenuItem {
	marked := make([]config.MenuItem, 0, len(items))

	for _, item := range items {
		item.Label = icons.Label(icons.UI().Restart, item.Label)
		marked = append(marked, item)
	}

	return marked
}
