package config

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	lua "github.com/yuin/gopher-lua"
)

const (
	initFile       = "init.lua"
	luaModulesDir  = "lua"
	initLuaTimeout = time.Second
	notAppliedNote = "(init.lua not applied)"
)

type InitLua struct {
	Err      error
	Settings map[string]bool
	Bindings map[Binding]bool

	jsonSettings Settings
	jsonKeymap   Keymap
}

func (i InitLua) Message() string {
	if i.Err == nil {
		return ""
	}

	return i.Err.Error()
}

type Binding struct{ Scope, Key string }

func (c *Config) applyInitLua(userDir string) {
	if userDir == "" {
		return
	}

	source, err := os.ReadFile(filepath.Join(userDir, initFile))

	if errors.Is(err, fs.ErrNotExist) {
		return
	}

	var staged *stage

	if err == nil {
		staged, err = newStage(c.Settings, c.Keymap)
	}

	if err == nil {
		err = staged.run(userDir, source)
	}

	if err != nil {
		c.Init.Err = fmt.Errorf("%s %s", luaMessage(err), notAppliedNote)

		return
	}

	c.Settings, c.Keymap, c.Init = staged.settings, staged.keymap, staged.locked
}

func (s *stage) run(userDir string, source []byte) error {
	state := sandbox(userDir)
	defer state.Close()

	ctx, cancel := context.WithTimeout(context.Background(), initLuaTimeout)
	defer cancel()

	state.SetContext(ctx)
	state.SetGlobal("tie", s.api(state))

	chunk, err := state.Load(bytes.NewReader(source), initFile)

	if err != nil {
		return err
	}

	state.Push(chunk)

	return state.PCall(0, 0, nil)
}

var safeLibs = []struct {
	name string
	open lua.LGFunction
}{
	{lua.BaseLibName, lua.OpenBase},
	{lua.LoadLibName, lua.OpenPackage},
	{lua.TabLibName, lua.OpenTable},
	{lua.StringLibName, lua.OpenString},
	{lua.MathLibName, lua.OpenMath},
}

var removedGlobals = []string{"dofile", "loadfile", "print", "_printregs"}

func sandbox(userDir string) *lua.LState {
	state := lua.NewState(lua.Options{SkipOpenLibs: true})

	for _, lib := range safeLibs {
		state.Push(state.NewFunction(lib.open))
		state.Push(lua.LString(lib.name))
		state.Call(1, 0)
	}

	for _, name := range removedGlobals {
		state.SetGlobal(name, lua.LNil)
	}

	guardListFunctions(state)

	packages := state.GetGlobal(lua.LoadLibName).(*lua.LTable)
	packages.RawSetString("loadlib", lua.LNil)
	loaders := state.NewTable()
	loaders.Append(state.NewFunction(moduleLoader(filepath.Join(userDir, luaModulesDir))))
	packages.RawSetString("loaders", loaders)
	state.G.Registry.RawSetString("_LOADERS", loaders)

	return state
}

func luaMessage(err error) string {
	var luaErr *lua.ApiError

	if errors.As(err, &luaErr) {
		return strings.Join(strings.Fields(luaErr.Object.String()), " ")
	}

	return err.Error()
}
