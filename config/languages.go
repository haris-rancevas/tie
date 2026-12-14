package config

import (
	"encoding/json"
)

type FileType struct {
	Server     string `json:"server"`
	LanguageID string `json:"languageId"`
}

type Languages struct {
	Servers    map[string][]string        `json:"servers"`
	Install    map[string][]string        `json:"install"`
	Fallback   map[string][]string        `json:"fallback"`
	Roots      map[string][]string        `json:"roots"`
	Extensions map[string]FileType        `json:"extensions"`
	Comments   map[string]string          `json:"comments"`
	PlainText  []string                   `json:"plainText"`
	Snippets   map[string][]string        `json:"snippets"`
	Settings   map[string]json.RawMessage `json:"settings"`
}
