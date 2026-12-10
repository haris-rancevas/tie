package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	configDirMode  = 0o755
	configFileMode = 0o644
)

func SaveSettings(userDir string, s Settings) error { return save(userDir, "settings.json", s) }

func SaveKeymap(userDir string, k Keymap) error { return save(userDir, keymapFile, k) }

func save(userDir, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")

	if err != nil {
		return err
	}

	if err := os.MkdirAll(userDir, configDirMode); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(userDir, name), append(data, '\n'), configFileMode)
}
