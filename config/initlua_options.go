package config

import (
	"errors"
	"fmt"
	"math"

	lua "github.com/yuin/gopher-lua"
)

var (
	errNilSetting  = errors.New("want a value, got nil")
	errOutOfRange  = errors.New("number out of range")
	errNilListItem = errors.New("list items cannot be nil")
)

func (s *stage) setOption(state *lua.LState) int {
	key := state.CheckString(optionKeyArg)

	updated, err := s.withOption(key, state.Get(optionValueArg))

	if err != nil {
		state.RaiseError("%s", settingError(key, err))
	}

	s.settings = updated
	s.locked.Settings[key] = true

	return 0
}

func (s *stage) withOption(key string, value lua.LValue) (Settings, error) {
	converted, err := goValue(value)

	if err == nil && converted == nil {
		err = errNilSetting
	}

	if err != nil {
		return Settings{}, err
	}

	fields, err := fieldsOf(s.settings)

	if err != nil {
		return Settings{}, err
	}

	mergeFields(fields, map[string]any{key: converted})

	var updated Settings

	return updated, decodeStrict(fields, &updated)
}

func mergeFields(base, patch map[string]any) {
	for name, value := range patch {
		nestedPatch, isTable := value.(map[string]any)
		nestedBase, baseIsTable := base[name].(map[string]any)

		if isTable && baseIsTable {
			mergeFields(nestedBase, nestedPatch)

			continue
		}

		base[name] = value
	}
}

func (s *stage) getOption(state *lua.LState) int {
	fields, err := fieldsOf(s.settings)

	if err != nil {
		state.RaiseError("%v", err)
	}

	key := state.CheckString(optionKeyArg)
	state.Push(readOnly(state, key, luaValue(state, fields[key])))

	return 1
}

func cloneSettings(s Settings) (Settings, error) {
	var clone Settings

	return clone, decodeStrict(s, &clone)
}

func goValue(value lua.LValue) (any, error) {
	switch v := value.(type) {
	case *lua.LNilType:
		return nil, nil
	case lua.LBool:
		return bool(v), nil
	case lua.LNumber:
		return goNumber(float64(v))
	case lua.LString:
		return string(v), nil
	case *lua.LTable:
		return goTable(v)
	}

	return nil, fmt.Errorf("unsupported value %s", value.Type())
}

func goNumber(n float64) (any, error) {
	if math.IsInf(n, 0) || math.IsNaN(n) {
		return nil, errOutOfRange
	}

	return n, nil
}
