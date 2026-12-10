package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	lua "github.com/yuin/gopher-lua"
)

const (
	moduleSeparator = "."
	luaExtension    = ".lua"
)

func moduleLoader(modulesDir string) lua.LGFunction {
	return func(state *lua.LState) int {
		name := state.CheckString(1)
		path := filepath.Join(modulesDir, strings.ReplaceAll(name, moduleSeparator, string(filepath.Separator))+luaExtension)

		if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
			state.Push(lua.LString("no file " + path))

			return 1
		}

		chunk, err := state.LoadFile(path)

		if err != nil {
			state.RaiseError("%v", err)
		}

		state.Push(chunk)

		return 1
	}
}
