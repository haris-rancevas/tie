package config

import lua "github.com/yuin/gopher-lua"

const (
	tableLibrary = "table"
	listIterator = "ipairs"
	listArgument = 1
)

var listEditors = []string{"insert", "remove"}

func guardListFunctions(state *lua.LState) {
	tables := state.GetGlobal(tableLibrary).(*lua.LTable)

	for _, name := range listEditors {
		tables.RawSetString(name, withListArgument(state, tables.RawGetString(name), refuseEdit))
	}

	state.SetGlobal(listIterator, withListArgument(state, state.GetGlobal(listIterator), readItems))
}

func refuseEdit(state *lua.LState, list readOnlyList) lua.LValue {
	state.RaiseError("%s", list.editError())

	return lua.LNil
}

func readItems(_ *lua.LState, list readOnlyList) lua.LValue { return list.items }

func withListArgument(state *lua.LState, original lua.LValue, onList func(*lua.LState, readOnlyList) lua.LValue) *lua.LFunction {
	return state.NewFunction(func(state *lua.LState) int {
		top := state.GetTop()
		args := make([]lua.LValue, top)

		for i := range args {
			args[i] = state.Get(i + 1)
		}

		if proxy, isUserData := state.Get(listArgument).(*lua.LUserData); isUserData {
			if list, isList := proxy.Value.(readOnlyList); isList {
				args[listArgument-1] = onList(state, list)
			}
		}

		if err := state.CallByParam(lua.P{Fn: original, NRet: lua.MultRet}, args...); err != nil {
			state.RaiseError("%v", err)
		}

		return state.GetTop() - top
	})
}
