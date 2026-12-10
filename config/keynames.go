package config

import (
	"maps"
	"slices"
	"strings"
	"sync"
)

var vimKeyNames = map[string]string{
	"cr": "enter", "esc": "esc", "tab": "tab", "bs": "backspace", "space": " ",
	"up": "up", "down": "down", "left": "left", "right": "right",
	"home": "home", "end": "end", "pageup": "pgup", "pagedown": "pgdown",
}

func vimBase(name string) (string, bool) {
	if named, ok := vimKeyNames[strings.ToLower(name)]; ok {
		return named, true
	}

	return name, len([]rune(name)) == 1
}

func tieBase(name string) (string, bool) {
	named := slices.Contains(slices.Collect(maps.Values(vimKeyNames)), name) || slices.Contains(defaultKeyNames(), name)

	return name, named || len([]rune(name)) == 1
}

var defaultKeyNames = sync.OnceValue(func() []string {
	var names []string

	for _, bound := range defaultKeymap().scopes() {
		for key := range bound {
			fields := strings.Split(key, tieSeparator)
			names = append(names, fields[len(fields)-1])
		}
	}

	return names
})

const shiftTab = "tab"

var shiftedKeyNames = sync.OnceValue(func() []string {
	names := []string{shiftTab}

	for _, bound := range defaultKeymap().scopes() {
		for key := range bound {
			if name, shifted := strings.CutPrefix(key, shiftModifier+tieSeparator); shifted {
				names = append(names, name)
			}
		}
	}

	return names
})
