package breadcrumbs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"tie/config"
	"tie/internal/ui/icons"
)

const (
	browsePrefix = "browse:"
	openPrefix   = "open:"
	separator    = "-"
)

// Contents lists a folder as menu items: a way back up, then its folders and files.
func Contents(root, folder string, hidden func(name, path string) bool) []config.MenuItem {
	var items, files []config.MenuItem

	if folder != root {
		parent := filepath.Dir(folder)
		items = append(items, config.MenuItem{Label: icons.Label(icons.UI().Back, "Back to "+filepath.Base(parent)), Action: browsePrefix + parent}, config.MenuItem{Label: separator})
	}

	entries, _ := os.ReadDir(folder)

	for _, entry := range entries {
		path := filepath.Join(folder, entry.Name())

		if hidden(entry.Name(), path) {
			continue
		}

		if entry.IsDir() {
			items = append(items, config.MenuItem{Label: icons.Label(icons.DestinationIcon(icons.Folder), entry.Name()), Action: browsePrefix + path})
		} else {
			files = append(files, config.MenuItem{Label: icons.Label(icons.For(path, false, false).Glyph, entry.Name()), Action: openPrefix + path})
		}
	}

	return append(items, files...)
}

// Index finds the item that opens path, so the list can start on the current file.
func Index(items []config.MenuItem, path string) int {
	return slices.IndexFunc(items, func(item config.MenuItem) bool { return item.Action == openPrefix+path })
}

// Chosen tells a menu action from Contents apart from any other.
func Chosen(action string) (path string, isFolder, ok bool) {
	if path, ok := strings.CutPrefix(action, browsePrefix); ok {
		return path, true, true
	}

	path, ok = strings.CutPrefix(action, openPrefix)

	return path, false, ok
}
