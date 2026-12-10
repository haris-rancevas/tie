package config

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"sync"

	lua "github.com/yuin/gopher-lua"
)

const (
	optionKeyArg   = 2
	optionValueArg = 3
	scopeArg       = 1
	keyArg         = 2
	actionArg      = 3
)

type stage struct {
	settings Settings
	keymap   Keymap
	locked   InitLua
}

func newStage(settings Settings, keymap Keymap) (*stage, error) {
	staged, err := cloneSettings(settings)

	if err != nil {
		return nil, err
	}

	locked := InitLua{Settings: map[string]bool{}, Bindings: map[Binding]bool{}, jsonSettings: settings, jsonKeymap: copyKeymap(keymap)}

	return &stage{settings: staged, keymap: copyKeymap(keymap), locked: locked}, nil
}

var defaultKeymap = sync.OnceValue(func() Keymap {
	var k Keymap

	if err := loadDefault(keymapFile, &k); err != nil {
		panic("embedded keymap is invalid: " + err.Error())
	}

	return k
})

func copyKeymap(k Keymap) Keymap {
	return Keymap{Global: maps.Clone(k.Global), Editor: maps.Clone(k.Editor), Tree: maps.Clone(k.Tree)}
}

func (k Keymap) scopes() map[string]map[string]string {
	return map[string]map[string]string{"global": k.Global, "editor": k.Editor, "tree": k.Tree}
}

func (s *stage) api(state *lua.LState) *lua.LTable {
	options := state.NewTable()
	recorder := state.NewTable()
	state.SetField(recorder, "__newindex", state.NewFunction(s.setOption))
	state.SetField(recorder, "__index", state.NewFunction(s.getOption))
	state.SetMetatable(options, recorder)

	keymap := state.NewTable()
	state.SetField(keymap, "set", state.NewFunction(s.bindKey))

	tie := state.NewTable()
	state.SetField(tie, "opt", options)
	state.SetField(tie, "keymap", keymap)

	return tie
}

func (s *stage) bindKey(state *lua.LState) int {
	scope, written, action := state.CheckString(scopeArg), state.CheckString(keyArg), state.CheckString(actionArg)

	bound, known := s.keymap.scopes()[scope]

	if !known {
		state.RaiseError("tie.keymap.set: unknown scope %q", scope)
	}

	key, err := tieKey(written)

	if err != nil {
		state.RaiseError("tie.keymap.set: %v", err)
	}

	if !knownAction(scope, action) {
		state.RaiseError("tie.keymap.set: unknown action %q for %s in %s", action, key, scope)
	}

	bound[key] = action
	s.locked.Bindings[Binding{scope, key}] = true

	return 0
}

func decodeStrict(value, target any) error {
	data, err := json.Marshal(value)

	if err != nil {
		return err
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	return decoder.Decode(target)
}

func knownAction(scope, action string) bool {
	return slices.Contains(slices.Collect(maps.Values(defaultKeymap().scopes()[scope])), action) || slices.Contains(menuActions(), action)
}
