package config

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

//go:embed *.json themes/*.json samples/*
var defaults embed.FS

type Settings struct {
	TabWidth        int       `json:"tabWidth"`
	SidebarWidth    int       `json:"sidebarWidth"`
	SyntaxTheme     string    `json:"syntaxTheme"`
	HoverDelayMs    int       `json:"hoverDelayMs"`
	MultiClickMs    int       `json:"multiClickMs"`
	MaxFileBytes    int64     `json:"maxFileBytes"`
	ShowHiddenFiles bool      `json:"showHiddenFiles"`
	ShowIgnored     bool      `json:"showIgnoredFiles"`
	Theme           string    `json:"theme"`
	GitRefreshMs    int       `json:"gitRefreshMs"`
	StatusBar       StatusBar `json:"statusBar"`
}

type StatusBar struct {
	Left  []string `json:"left"`
	Right []string `json:"right"`
}

func (s Settings) GitRefresh() time.Duration { return time.Duration(s.GitRefreshMs) * time.Millisecond }

func (s Settings) HoverDelay() time.Duration { return time.Duration(s.HoverDelayMs) * time.Millisecond }
func (s Settings) MultiClick() time.Duration { return time.Duration(s.MultiClickMs) * time.Millisecond }

type Theme struct {
	Name            string            `json:"name"`
	SyntaxTheme     string            `json:"syntaxTheme"`
	Background      string            `json:"background"`
	PanelBackground string            `json:"panelBackground"`
	Border          string            `json:"border"`
	Foreground      string            `json:"foreground"`
	Muted           string            `json:"muted"`
	Accent          string            `json:"accent"`
	ModalBorder     string            `json:"modalBorder"`
	Success         string            `json:"success"`
	Selection       string            `json:"selection"`
	SearchMatch     string            `json:"searchMatch"`
	CursorLine      string            `json:"cursorLine"`
	Error           string            `json:"error"`
	Warning         string            `json:"warning"`
	StatusBar       string            `json:"statusBar"`
	BrightText      string            `json:"brightText"`
	DarkText        string            `json:"darkText"`
	Git             map[string]Marker `json:"git"`
	GitGutter       map[string]Marker `json:"gitGutter"`
}

type Marker struct {
	Color string `json:"color"`
	Badge string `json:"badge"`
	Glyph string `json:"glyph"`
}

type Icon struct {
	Glyph string `json:"glyph"`
	Color string `json:"color"`
}

type Icons struct {
	Folder      Icon            `json:"folder"`
	FolderOpen  Icon            `json:"folderOpen"`
	File        Icon            `json:"file"`
	ByName      map[string]Icon `json:"byName"`
	ByExtension map[string]Icon `json:"byExtension"`
	UI          UIIcons         `json:"ui"`
}

type UIIcons struct {
	Files      string `json:"files"`
	Settings   string `json:"settings"`
	Close      string `json:"close"`
	Palette    string `json:"palette"`
	Clock      string `json:"clock"`
	Errors     string `json:"errors"`
	Warnings   string `json:"warnings"`
	Branch     string `json:"branch"`
	Resize     string `json:"resize"`
	Grip       string `json:"grip"`
	Running    string `json:"running"`
	TabClose   string `json:"tabClose"`
	Check      string `json:"check"`
	Unchecked  string `json:"unchecked"`
	Preview    string `json:"preview"`
	Code       string `json:"code"`
	Back       string `json:"back"`
	Dropdown   string `json:"dropdown"`
	Rule       string `json:"rule"`
	Copy       string `json:"copy"`
	PreviewTab string `json:"previewTab"`
}

type FileType struct {
	Server     string `json:"server"`
	LanguageID string `json:"languageId"`
}

type Languages struct {
	Servers    map[string][]string `json:"servers"`
	Extensions map[string]FileType `json:"extensions"`
}

type Keymap struct {
	Global map[string]string `json:"global"`
	Editor map[string]string `json:"editor"`
	Tree   map[string]string `json:"tree"`
}

type MenuItem struct {
	Label  string `json:"label"`
	Action string `json:"action"`
}

func (i MenuItem) IsSeparator() bool { return i.Label == "-" }

type Menu struct {
	Title string     `json:"title"`
	Items []MenuItem `json:"items"`
}

type Menus struct {
	MenuBar       []Menu     `json:"menuBar"`
	ExplorerItem  []MenuItem `json:"explorerItem"`
	ExplorerEmpty []MenuItem `json:"explorerEmpty"`
	ConfirmDelete []MenuItem `json:"confirmDelete"`
	Palette       []MenuItem `json:"palette"`
}

type SettingItem struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Description string   `json:"description"`
	Choices     []any    `json:"choices"`
	ChoicesFrom string   `json:"choicesFrom"`
	Labels      []string `json:"labels"`
	Unit        string   `json:"unit"`
}

type SettingCategory struct {
	Name        string        `json:"name"`
	Items       []SettingItem `json:"items"`
	Keybindings bool          `json:"keybindings"`
	Preview     bool          `json:"preview"`
	Icon        string        `json:"icon"`
}

type SettingsSchema struct {
	Categories []SettingCategory `json:"categories"`
}

type Config struct {
	Dir       string
	Settings  Settings
	Themes    map[string]Theme
	Icons     Icons
	Languages Languages
	Keymap    Keymap
	Menus     Menus
	Schema    SettingsSchema
}

func (c *Config) files() map[string]any {
	return map[string]any{
		"settings.json":        &c.Settings,
		"icons.json":           &c.Icons,
		"languages.json":       &c.Languages,
		"keymap.json":          &c.Keymap,
		"menus.json":           &c.Menus,
		"settings_schema.json": &c.Schema,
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
	themes, err := loadThemes(userDir)
	c.Themes = themes
	return c, err
}

func loadThemes(userDir string) (map[string]Theme, error) {
	themes := map[string]Theme{}
	builtIn, _ := fs.Glob(defaults, "themes/*.json")
	for _, path := range builtIn {
		var t Theme
		if err := loadDefault(path, &t); err != nil {
			return nil, err
		}
		themes[themeKey(path)] = t
	}
	custom, _ := filepath.Glob(filepath.Join(userDir, "themes", "*.json"))
	for _, path := range custom {
		t := themes["dark"]
		if err := loadUserOverride(filepath.Dir(path), filepath.Base(path), &t); err != nil {
			return nil, err
		}
		themes[themeKey(path)] = t
	}
	return themes, nil
}

func themeKey(path string) string { return strings.TrimSuffix(filepath.Base(path), ".json") }

func (c *Config) ActiveTheme() Theme {
	if t, ok := c.Themes[c.Settings.Theme]; ok {
		return t
	}
	return c.Themes["default"]
}

func (c *Config) ResolvedSettings() Settings {
	s := c.Settings
	if s.SyntaxTheme == "" || s.SyntaxTheme == "auto" {
		s.SyntaxTheme = c.ActiveTheme().SyntaxTheme
	}
	return s
}

func (c *Config) ThemeNames() []string {
	return slices.Sorted(maps.Keys(c.Themes))
}

func Default() *Config {
	c, err := Load("")
	if err != nil {
		panic("embedded config is invalid: " + err.Error())
	}
	return c
}

func loadDefault(name string, target any) error {
	data, err := defaults.ReadFile(name)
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
		return filepath.Join(xdg, "ide")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "ide")
}

const previewSamplePath = "samples/preview.go.txt"

const PreviewSampleName = "preview.go"

func PreviewSample() string {
	data, _ := defaults.ReadFile(previewSamplePath)
	return string(data)
}
