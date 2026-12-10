package config

import "sync"

const (
	menusFile   = "menus.json"
	actionField = "action"
)

var menuActions = sync.OnceValue(func() []string {
	var menus any

	if err := loadDefault(menusFile, &menus); err != nil {
		panic("embedded menus are invalid: " + err.Error())
	}

	return appendActions(nil, menus)
})

func appendActions(actions []string, node any) []string {
	switch v := node.(type) {
	case map[string]any:
		if action, ok := v[actionField].(string); ok && action != "" {
			actions = append(actions, action)
		}

		for _, child := range v {
			actions = appendActions(actions, child)
		}
	case []any:
		for _, child := range v {
			actions = appendActions(actions, child)
		}
	}

	return actions
}
