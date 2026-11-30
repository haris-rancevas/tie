package settings

import (
	"cmp"
	"slices"
)

type binding struct{ key, action, context string }

var contexts = []string{"global", "editor", "tree"}

func (p *Panel) contextMap(context string) map[string]string {
	switch context {
	case "editor":
		return p.keymap.Editor
	case "tree":
		return p.keymap.Tree
	default:
		return p.keymap.Global
	}
}

func (p *Panel) bindings() []binding {
	var all []binding
	for _, context := range contexts {
		for key, action := range p.contextMap(context) {
			all = append(all, binding{key, action, context})
		}
	}
	slices.SortFunc(all, func(a, b binding) int {
		return cmp.Or(cmp.Compare(slices.Index(contexts, a.context), slices.Index(contexts, b.context)),
			cmp.Compare(a.action, b.action), cmp.Compare(a.key, b.key))
	})
	return all
}

func (p *Panel) record(key string) bool {
	p.recording, p.message = false, ""
	if key == "esc" {
		return false
	}
	old := p.rows()[p.selected].binding
	bound := p.contextMap(old.context)
	if replaced := bound[key]; replaced != "" && replaced != old.action {
		p.message = key + " was bound to " + replaced
	}
	delete(bound, old.key)
	bound[key] = old.action
	p.selected = slices.IndexFunc(p.rows(), func(r row) bool {
		return r.kind == rowBinding && r.binding == binding{key, old.action, old.context}
	})
	return true
}
