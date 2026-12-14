package panel

import (
	"slices"

	"tie/internal/feature/settings/internal/panel/bindings"
)

func (p *Model) record(key string) bool {
	p.recording, p.message = false, ""
	if key == "esc" {
		return false
	}

	old := p.rows()[p.selected].binding
	if replaced := p.rebind(old, key); replaced != "" && replaced != old.Action {
		p.message = key + " was bound to " + replaced
	}

	return true
}

func (p *Model) rebind(old bindings.Binding, key string) string {
	next, replaced := old.Replace(p.keymap, key)
	p.selected = slices.IndexFunc(p.rows(), func(r row) bool { return r.kind == rowBinding && r.binding == next })

	return replaced
}
