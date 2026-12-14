package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

func SaveSettings(userDir string, s Settings) error { return save(userDir, "settings.json", s) }

func SaveKeymap(userDir string, k Keymap) error { return save(userDir, "keymap.json", k) }

func save(userDir, name string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")

	if err != nil {
		return err
	}

	if err := os.MkdirAll(userDir, 0o755); err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(userDir, name), append(data, '\n'), 0o644)
}

func UserDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "tie")
	}

	home, err := os.UserHomeDir()

	if err != nil {
		return ""
	}

	return filepath.Join(home, ".config", "tie")
}

const previewSamplePath = "samples/preview.go.txt"

const PreviewSampleName = "preview.go"

func PreviewSample() string {
	data, _ := DefaultFile(previewSamplePath)

	return string(data)
}
