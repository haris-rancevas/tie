package settings

import (
	"encoding/json"
	"fmt"
	"maps"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"ide/config"
)

type pane int

const (
	paneCategories pane = iota
	paneItems
)

type Dialog struct {
	schema     config.SettingsSchema
	original   config.Settings
	values     map[string]any
	keymap     config.Keymap
	choiceSets map[string][]any
	category   int
	item       int
	pane       pane
	searching  bool
	query      string
	recording  bool
	confirming bool
	dirty      bool
	done       bool
	saved      bool
	message    string
	x, y, w, h int
	areas      []area
}

func New(cfg *config.Config, choiceSets map[string][]string) *Dialog {
	d := &Dialog{schema: cfg.Schema, original: cfg.Settings, keymap: copyKeymap(cfg.Keymap), choiceSets: map[string][]any{}}
	data, _ := json.Marshal(cfg.Settings)
	json.Unmarshal(data, &d.values)
	for name, set := range choiceSets {
		for _, choice := range set {
			d.choiceSets[name] = append(d.choiceSets[name], choice)
		}
	}
	return d
}

func copyKeymap(k config.Keymap) config.Keymap {
	return config.Keymap{Global: maps.Clone(k.Global), Editor: maps.Clone(k.Editor), Tree: maps.Clone(k.Tree)}
}

func (d *Dialog) SetBounds(x, y, w, h int) { d.x, d.y, d.w, d.h = x, y, w, h }

func (d *Dialog) Done() bool  { return d.done }
func (d *Dialog) Saved() bool { return d.saved }

func (d *Dialog) Settings() config.Settings {
	result := d.original
	data, _ := json.Marshal(d.values)
	json.Unmarshal(data, &result)
	return result
}

func (d *Dialog) Keymap() config.Keymap { return d.keymap }

func (d *Dialog) currentCategory() config.SettingCategory { return d.schema.Categories[d.category] }

func (d *Dialog) itemCount() int {
	if d.currentCategory().Keybindings {
		return len(d.bindings())
	}
	return len(d.currentCategory().Items)
}

func (d *Dialog) currentItem() (config.SettingItem, bool) {
	items := d.currentCategory().Items
	if d.item >= len(items) {
		return config.SettingItem{}, false
	}
	return items[d.item], true
}

func (d *Dialog) Update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		d.key(msg)
	case tea.MouseMsg:
		d.mouse(msg)
	}
	return nil
}

func (d *Dialog) key(msg tea.KeyMsg) {
	switch {
	case d.recording:
		d.record(msg.String())
	case d.searching:
		d.searchKey(msg)
	case msg.String() == "ctrl+s":
		d.save()
	case msg.Type == tea.KeyEsc:
		d.requestClose()
	case !d.confirming:
		d.navigate(msg.String())
	}
}

var navigation = map[string]func(d *Dialog){
	"/":     func(d *Dialog) { d.searching, d.query = true, "" },
	"tab":   (*Dialog).switchPane,
	"up":    func(d *Dialog) { d.move(-1) },
	"down":  func(d *Dialog) { d.move(1) },
	"left":  func(d *Dialog) { d.adjust(-1) },
	"right": func(d *Dialog) { d.adjust(1) },
	" ":     (*Dialog).activate,
	"enter": (*Dialog).activate,
}

func (d *Dialog) navigate(key string) {
	if action, ok := navigation[key]; ok {
		action(d)
	}
}

func (d *Dialog) switchPane() {
	if d.pane == paneCategories {
		d.pane = paneItems
		return
	}
	d.pane = paneCategories
}

func (d *Dialog) move(step int) {
	if d.pane == paneCategories {
		d.selectCategory(d.category + step)
		return
	}
	d.item = max(0, min(d.item+step, d.itemCount()-1))
}

func (d *Dialog) selectCategory(i int) {
	d.category = max(0, min(i, len(d.schema.Categories)-1))
	d.item = 0
}

func (d *Dialog) adjust(step int) {
	if d.pane == paneCategories {
		d.pane = paneItems
		return
	}
	if item, ok := d.currentItem(); ok {
		d.change(item, step)
	}
}

func (d *Dialog) activate() {
	switch {
	case d.pane == paneCategories:
		d.pane = paneItems
	case d.currentCategory().Keybindings:
		d.startRecording()
	default:
		d.adjust(1)
	}
}

func (d *Dialog) change(item config.SettingItem, step int) {
	if on, isToggle := d.values[item.Key].(bool); isToggle {
		d.values[item.Key] = !on
	} else if choices := d.choices(item); len(choices) > 0 {
		d.values[item.Key] = choices[(d.choiceIndex(item)+step+len(choices))%len(choices)]
	}
	d.dirty = true
}

func (d *Dialog) choices(item config.SettingItem) []any {
	if set, named := d.choiceSets[item.ChoicesFrom]; named {
		return set
	}
	return item.Choices
}

func (d *Dialog) choiceIndex(item config.SettingItem) int {
	current := fmt.Sprint(d.values[item.Key])
	for i, choice := range d.choices(item) {
		if fmt.Sprint(choice) == current {
			return i
		}
	}
	return 0
}

func (d *Dialog) valueLabel(item config.SettingItem) string {
	on, isToggle := d.values[item.Key].(bool)
	switch {
	case isToggle && on:
		return "[x]"
	case isToggle:
		return "[ ]"
	default:
		return "‹ " + d.choiceLabel(item) + " ›"
	}
}

func (d *Dialog) choiceLabel(item config.SettingItem) string {
	i := d.choiceIndex(item)
	if i < len(item.Labels) {
		return item.Labels[i]
	}
	return strings.TrimSpace(formatValue(d.values[item.Key]) + " " + item.Unit)
}

func formatValue(v any) string {
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

func (d *Dialog) searchKey(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEsc:
		d.searching = false
	case tea.KeyEnter:
		d.searching = false
		d.jumpToMatch()
	case tea.KeyBackspace:
		runes := []rune(d.query)
		d.query = string(runes[:max(0, len(runes)-1)])
	case tea.KeyRunes, tea.KeySpace:
		d.query += string(msg.Runes)
	}
}

func (d *Dialog) jumpToMatch() {
	query := strings.ToLower(d.query)
	for c, category := range d.schema.Categories {
		for i, item := range category.Items {
			if strings.Contains(strings.ToLower(item.Label+" "+item.Description), query) {
				d.category, d.item, d.pane = c, i, paneItems
				return
			}
		}
	}
	d.message = "No setting matches " + d.query
}

func (d *Dialog) requestClose() {
	if d.dirty {
		d.confirming = true
		return
	}
	d.done = true
}

func (d *Dialog) save()    { d.done, d.saved = true, true }
func (d *Dialog) discard() { d.done = true }
