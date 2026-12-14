package project

import (
	"encoding/json"
	"os"
	"path/filepath"
)

var typescriptLib = filepath.Join("typescript", "lib")

const tsserver = "tsserver.js"

func WithTypeScript(settings json.RawMessage, root, program, home string) json.RawMessage {
	if exists(filepath.Join(root, "node_modules", typescriptLib)) {
		return settings
	}

	options := map[string]any{}

	if len(settings) > 0 && json.Unmarshal(settings, &options) != nil {
		return settings
	}

	if _, chosen := options["tsserver"]; chosen {
		return settings
	}

	for _, lib := range []string{besideServer(program), filepath.Join(home, ".bun", "install", "global", "node_modules", typescriptLib)} {
		if lib != "" && exists(filepath.Join(lib, tsserver)) {
			options["tsserver"] = map[string]string{"path": lib}
			added, _ := json.Marshal(options)

			return added
		}
	}

	return settings
}

func besideServer(program string) string {
	real, err := filepath.EvalSymlinks(program)

	if err != nil {
		return ""
	}

	for dir := filepath.Dir(real); dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if filepath.Base(dir) == "node_modules" {
			return filepath.Join(dir, typescriptLib)
		}
	}

	return ""
}

func exists(path string) bool {
	_, err := os.Stat(path)

	return err == nil
}
