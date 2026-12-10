package settings

import "tie/config"

type Option struct {
	Label  string
	Key    string
	Value  any
	Toggle bool
	On     bool
}

const optionSeparator = ": "

func (p *Panel) Options() []Option {
	var options []Option

	for _, category := range p.schema.Categories {
		for _, item := range category.Items {
			if p.locked.Settings[item.Key] {
				continue
			}

			options = append(options, p.optionsFor(item)...)
		}
	}

	return options
}

func (p *Panel) optionsFor(item config.SettingItem) []Option {
	if on, isToggle := p.values[item.Key].(bool); isToggle {
		return []Option{{Label: item.Label, Key: item.Key, Value: !on, Toggle: true, On: on}}
	}

	var options []Option

	for i, choice := range p.choices(item) {
		options = append(options, Option{Label: item.Label + optionSeparator + p.labelOf(item, i), Key: item.Key, Value: choice})
	}

	return options
}

func (p *Panel) With(key string, value any) config.Settings {
	p.values[key] = value

	return p.Settings()
}
