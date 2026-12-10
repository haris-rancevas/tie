package config

import (
	"fmt"

	lua "github.com/yuin/gopher-lua"
)

func goTable(table *lua.LTable) (any, error) {
	if table.MaxN() > 0 {
		return goList(table)
	}

	fields := map[string]any{}

	var err error
	table.ForEach(func(key, value lua.LValue) {
		if err != nil {
			return
		}

		name, isName := key.(lua.LString)

		if !isName {
			err = fmt.Errorf("unsupported table key %s", key.String())

			return
		}

		fields[string(name)], err = goValue(value)
	})

	if err != nil || len(fields) == 0 {
		return nil, err
	}

	return fields, nil
}

func goList(table *lua.LTable) ([]any, error) {
	items := make([]any, table.MaxN())

	for i := range items {
		item, err := goValue(table.RawGetInt(i + 1))

		if err == nil && item == nil {
			err = errNilListItem
		}

		if err != nil {
			return nil, err
		}

		items[i] = item
	}

	return items, nil
}

func luaValue(state *lua.LState, value any) lua.LValue {
	switch v := value.(type) {
	case bool:
		return lua.LBool(v)
	case float64:
		return lua.LNumber(v)
	case string:
		return lua.LString(v)
	case []any:
		table := state.NewTable()

		for _, item := range v {
			table.Append(luaValue(state, item))
		}

		return table
	case map[string]any:
		table := state.NewTable()

		for name, field := range v {
			table.RawSetString(name, luaValue(state, field))
		}

		return table
	}

	return lua.LNil
}
