package config

import (
	"encoding/json"
	"reflect"
	"strings"
)

func (i InitLua) SettingsToSave(s Settings) Settings {
	saved, fromJSON := reflect.ValueOf(&s).Elem(), reflect.ValueOf(i.jsonSettings)

	for n := range saved.NumField() {
		if i.Settings[jsonName(saved.Type().Field(n))] {
			saved.Field(n).Set(fromJSON.Field(n))
		}
	}

	return s
}

func jsonName(field reflect.StructField) string {
	name, _, _ := strings.Cut(field.Tag.Get("json"), ",")

	return name
}

func fieldsOf(s Settings) (map[string]any, error) {
	var fields map[string]any

	data, err := json.Marshal(s)

	if err != nil {
		return nil, err
	}

	return fields, json.Unmarshal(data, &fields)
}

func (i InitLua) KeymapToSave(k Keymap) Keymap {
	saved := copyKeymap(k)

	for binding := range i.Bindings {
		bound := saved.scopes()[binding.Scope]
		delete(bound, binding.Key)

		if action, inJSON := i.jsonKeymap.scopes()[binding.Scope][binding.Key]; inJSON {
			bound[binding.Key] = action
		}
	}

	return saved
}
