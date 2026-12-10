package config

import (
	"fmt"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

const pathSeparator = "."

type readOnlyList struct {
	path  string
	items *lua.LTable
}

func readOnly(state *lua.LState, path string, value lua.LValue) lua.LValue {
	table, isTable := value.(*lua.LTable)

	if !isTable {
		return value
	}

	if table.MaxN() > 0 {
		return listProxy(state, readOnlyList{path, table})
	}

	table.ForEach(func(key, field lua.LValue) {
		table.RawSet(key, readOnly(state, path+pathSeparator+key.String(), field))
	})

	return tableProxy(state, path, table)
}

func tableProxy(state *lua.LState, path string, table *lua.LTable) lua.LValue {
	guard := state.NewTable()
	state.SetField(guard, "__index", table)
	state.SetField(guard, "__newindex", state.NewFunction(func(state *lua.LState) int {
		field := state.CheckString(optionKeyArg)
		state.RaiseError("tie.opt.%s.%s is read-only: set tie.opt.%s = {%s = …}", path, field, path, field)

		return 0
	}))

	proxy := state.NewTable()
	state.SetMetatable(proxy, guard)

	return proxy
}

func listProxy(state *lua.LState, list readOnlyList) lua.LValue {
	guard := state.NewTable()
	state.SetField(guard, "__index", state.NewFunction(func(state *lua.LState) int {
		state.Push(list.items.RawGet(state.Get(optionKeyArg)))

		return 1
	}))
	state.SetField(guard, "__newindex", state.NewFunction(func(state *lua.LState) int {
		state.RaiseError("%s", list.editError())

		return 0
	}))
	state.SetField(guard, "__len", state.NewFunction(func(state *lua.LState) int {
		state.Push(lua.LNumber(list.items.Len()))

		return 1
	}))

	proxy := state.NewUserData()
	proxy.Value = list
	state.SetMetatable(proxy, guard)

	return proxy
}

func (l readOnlyList) editError() string {
	split := strings.LastIndex(l.path, pathSeparator)

	if split < 0 {
		return fmt.Sprintf("tie.opt.%s is read-only; set lists whole: tie.opt.%s = {…}", l.path, l.path)
	}

	parent, field := l.path[:split], l.path[split+len(pathSeparator):]

	return fmt.Sprintf("tie.opt.%s is read-only; set lists whole: tie.opt.%s = {%s = {…}}", l.path, parent, field)
}
