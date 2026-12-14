package bindings

import (
	"cmp"
	"slices"
	"strings"

	"tie/config"
)

type Binding struct{ Key, Action, Context string }

var contexts = []string{"global", "editor", "tree"}

func contextMap(keys config.Keymap, context string) map[string]string {
	switch context {
	case "editor":
		return keys.Editor
	case "tree":
		return keys.Tree
	default:
		return keys.Global
	}
}

func List(keys config.Keymap) []Binding {
	var all []Binding

	for _, context := range contexts {
		for key, action := range contextMap(keys, context) {
			all = append(all, Binding{key, action, context})
		}
	}

	slices.SortFunc(all, func(a, b Binding) int {
		return cmp.Or(cmp.Compare(slices.Index(contexts, a.Context), slices.Index(contexts, b.Context)),
			cmp.Compare(a.Action, b.Action), cmp.Compare(a.Key, b.Key))
	})

	return all
}

func (b Binding) Replace(keys config.Keymap, key string) (Binding, string) {
	bound := contextMap(keys, b.Context)
	previous := bound[key]
	delete(bound, b.Key)
	bound[key] = b.Action
	b.Key = key

	return b, previous
}

var clickModifiers = []string{"ctrl", "alt", "shift"}

func (b Binding) IsClick() bool { return strings.HasSuffix(b.Key, "+click") }

func (b Binding) NextClick(step int) string {
	current := slices.Index(clickModifiers, strings.TrimSuffix(b.Key, "+click"))
	return clickModifiers[(current+step+len(clickModifiers))%len(clickModifiers)] + "+click"
}
