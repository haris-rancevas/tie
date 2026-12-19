package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

type Config struct {
	Dir       string
	Settings  Settings
	Theme     Theme
	Icons     Icons
	Languages Languages
	Keymap    Keymap
	Menus     Menus
	Schema    SettingsSchema
	Snippets  map[string]map[string]Snippet
	Changelog []Release
}

// Release is one version's notes in the changelog, which lists the newest first.
type Release struct {
	Version string   `json:"version"`
	Changes []string `json:"changes"`
}

func (c *Config) files() map[string]any {
	return map[string]any{
		"settings.json":        &c.Settings,
		languagesFile:          &c.Languages,
		"keymap.json":          &c.Keymap,
		"menus.json":           &c.Menus,
		"settings_schema.json": &c.Schema,
		"theme.json":           &c.Theme,
		"snippets.json":        &c.Snippets,
	}
}

func Load(userDir string) (*Config, error) {
	c := &Config{Dir: userDir}

	for name, target := range c.files() {
		if err := loadDefault(name, target); err != nil {
			return nil, err
		}

		if err := loadUserOverride(userDir, name, target); err != nil {
			return nil, err
		}
	}

	if err := loadDefault(changelogFile, &c.Changelog); err != nil {
		return nil, err
	}

	if err := loadDefault(iconsFile, &c.Icons); err != nil {
		return nil, err
	}

	return c, c.addBundledSnippets()
}

func (c *Config) ResolvedSettings() Settings { return c.Resolve(c.Settings) }

func (c *Config) Resolve(s Settings) Settings {
	if s.SyntaxTheme == "" || s.SyntaxTheme == "auto" {
		s.SyntaxTheme = c.Theme.SyntaxTheme
	}

	return s
}

func Default() *Config {
	c, err := Load("")

	if err != nil {
		panic("embedded config is invalid: " + err.Error())
	}

	return c
}

var Builtin = sync.OnceValue(Default)

func DefaultFile(name string) ([]byte, error) { return defaults.ReadFile(name) }

func loadDefault(name string, target any) error {
	data, err := DefaultFile(name)

	if err != nil {
		return err
	}

	return decode(name, data, target)
}

func loadUserOverride(userDir, name string, target any) error {
	if userDir == "" {
		return nil
	}

	data, err := os.ReadFile(filepath.Join(userDir, name))

	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	if err != nil {
		return err
	}

	return decode(filepath.Join(userDir, name), data, target)
}

func decode(source string, data []byte, target any) error {
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}

	return nil
}
