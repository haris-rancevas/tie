package panel

import (
	"encoding/json"
	"maps"

	"tie/internal/feature/settings/internal/panel/bindings"

	"tie/config"
)

type rowKind int

const (
	rowGroup rowKind = iota
	rowSetting
	rowBinding
)

type row struct {
	kind    rowKind
	section int
	title   string
	item    config.SettingItem
	binding bindings.Binding
}

type Model struct {
	schema     config.SettingsSchema
	original   config.Settings
	values     map[string]any
	keymap     config.Keymap
	choiceSets map[string][]any
	selected   int
	current    int
	top        int
	recording  bool
	closed     bool
	message    string
	dropdown   *dropdown
	anchors    map[int]anchor
	preview    func(width int) string
	version    string
	changelog  []config.Release
	areas      []area
	lines      []line
	height     int

	followSelection bool
}

func New(cfg *config.Config, choiceSets map[string][]string) *Model {
	p := &Model{schema: cfg.Schema, original: cfg.Settings, changelog: cfg.Changelog, keymap: copyKeymap(cfg.Keymap), choiceSets: map[string][]any{}}
	data, _ := json.Marshal(cfg.Settings)
	json.Unmarshal(data, &p.values)

	for name, set := range choiceSets {
		for _, choice := range set {
			p.choiceSets[name] = append(p.choiceSets[name], choice)
		}
	}

	p.selected = noSelection

	return p
}

func copyKeymap(k config.Keymap) config.Keymap {
	return config.Keymap{Global: maps.Clone(k.Global), Editor: maps.Clone(k.Editor), Tree: maps.Clone(k.Tree)}
}

func (p *Model) SetPreview(render func(width int) string) { p.preview = render }

func (p *Model) SetVersion(version string) { p.version = version }

func (p *Model) Closed() bool    { return p.closed }
func (p *Model) close()          { p.closed = true }
func (p *Model) Recording() bool { return p.recording }

func (p *Model) Settings() config.Settings {
	result := p.original
	data, _ := json.Marshal(p.values)
	json.Unmarshal(data, &result)

	return result
}

func (p *Model) Keymap() config.Keymap { return p.keymap }

func (p *Model) rows() []row {
	var rows []row

	for section, category := range p.schema.Categories {
		if category.Keybindings {
			rows = append(rows, p.bindingRows(section)...)
			continue
		}

		for _, item := range category.Items {
			rows = append(rows, row{kind: rowSetting, section: section, item: item})
		}
	}

	return rows
}

func (p *Model) bindingRows(section int) []row {
	var rows []row
	context := ""

	for _, b := range bindings.List(p.keymap) {
		if b.Context != context {
			context = b.Context
			rows = append(rows, row{kind: rowGroup, section: section, title: contextTitles[context]})
		}

		rows = append(rows, row{kind: rowBinding, section: section, binding: b})
	}

	return rows
}

const noSelection = -1
