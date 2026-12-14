package config

import (
	"slices"
)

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
	Changelog   bool          `json:"changelog"`
	Icon        string        `json:"icon"`
}

type SettingsSchema struct {
	Categories []SettingCategory `json:"categories"`
}

func (s SettingsSchema) Without(key string) SettingsSchema {
	var kept SettingsSchema

	for _, category := range s.Categories {
		category.Items = slices.DeleteFunc(slices.Clone(category.Items), func(item SettingItem) bool { return item.Key == key })
		kept.Categories = append(kept.Categories, category)
	}

	return kept
}
