package config

import (
	"encoding/json"
	"maps"
	"slices"
)

type Snippet struct {
	Prefix      Lines  `json:"prefix"`
	Body        Lines  `json:"body"`
	Description string `json:"description"`
}

func (s *Snippet) UnmarshalJSON(data []byte) error {
	var body string

	if json.Unmarshal(data, &body) == nil {
		*s = Snippet{Body: Lines{body}}

		return nil
	}

	type plain Snippet

	return json.Unmarshal(data, (*plain)(s))
}

type Lines []string

func (l *Lines) UnmarshalJSON(data []byte) error {
	var one string

	if json.Unmarshal(data, &one) == nil {
		*l = Lines{one}

		return nil
	}

	return json.Unmarshal(data, (*[]string)(l))
}

func (c *Config) addBundledSnippets() error {
	user := c.Snippets
	c.Snippets = map[string]map[string]Snippet{}

	for language, files := range c.Languages.Snippets {
		c.Snippets[language] = map[string]Snippet{}

		for _, file := range files {
			var named map[string]Snippet

			if err := loadDefault("snippets/"+file+".json", &named); err != nil {
				return err
			}

			c.layer(language, named)
		}
	}

	for language, named := range user {
		if c.Snippets[language] == nil {
			c.Snippets[language] = map[string]Snippet{}
		}

		c.layer(language, named)
	}

	return nil
}

func (c *Config) layer(language string, named map[string]Snippet) {
	taken := map[string]bool{}

	for _, s := range named {
		for _, prefix := range s.Prefix {
			taken[prefix] = true
		}
	}

	maps.DeleteFunc(c.Snippets[language], func(_ string, s Snippet) bool {
		return slices.ContainsFunc(s.Prefix, func(prefix string) bool { return taken[prefix] })
	})
	maps.Copy(c.Snippets[language], named)
}
