package settings

import (
	"cmp"
	"slices"
)

type binding struct{ key, action, context string }

var contexts = []string{"global", "editor", "tree"}

func (d *Dialog) contextMap(context string) map[string]string {
	switch context {
	case "editor":
		return d.keymap.Editor
	case "tree":
		return d.keymap.Tree
	default:
		return d.keymap.Global
	}
}

func (d *Dialog) bindings() []binding {
	var all []binding
	for _, context := range contexts {
		for key, action := range d.contextMap(context) {
			all = append(all, binding{key, action, context})
		}
	}
	slices.SortFunc(all, func(a, b binding) int {
		return cmp.Or(cmp.Compare(slices.Index(contexts, a.context), slices.Index(contexts, b.context)),
			cmp.Compare(a.action, b.action), cmp.Compare(a.key, b.key))
	})
	return all
}

func (d *Dialog) startRecording() {
	if bindings := d.bindings(); d.item < len(bindings) {
		d.recording = true
		d.message = "Press the new key for " + bindings[d.item].action
	}
}

func (d *Dialog) record(key string) {
	d.recording, d.message = false, ""
	if key == "esc" {
		return
	}
	old := d.bindings()[d.item]
	bound := d.contextMap(old.context)
	if replaced := bound[key]; replaced != "" && replaced != old.action {
		d.message = key + " was bound to " + replaced + "; that binding was replaced"
	}
	delete(bound, old.key)
	bound[key] = old.action
	d.dirty = true
	d.item = slices.Index(d.bindings(), binding{key, old.action, old.context})
}
