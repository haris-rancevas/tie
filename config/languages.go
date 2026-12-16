package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

const languagesFile = "languages.json"

type FileType struct {
	Server     string `json:"server"`
	LanguageID string `json:"languageId"`
}

type Languages struct {
	Servers    map[string][]string        `json:"servers"`
	Install    map[string][]string        `json:"install,omitempty"`
	Fallback   map[string][]string        `json:"fallback,omitempty"`
	Roots      map[string][]string        `json:"roots,omitempty"`
	Files      map[string]FileType        `json:"files,omitempty"`
	Extensions map[string]FileType        `json:"extensions,omitempty"`
	Comments   map[string]string          `json:"comments,omitempty"`
	Snippets   map[string][]string        `json:"snippets,omitempty"`
	Settings   map[string]json.RawMessage `json:"settings,omitempty"`
}

func (l Languages) FileType(path string) (FileType, bool) {
	if fileType, ok := l.Files[filepath.Base(path)]; ok {
		return fileType, true
	}

	fileType, ok := l.Extensions[strings.ToLower(filepath.Ext(path))]

	return fileType, ok
}

func (l *Languages) AddServer(path string, command []string, languageID string) {
	id := filepath.Base(command[0])
	fileType := FileType{Server: id, LanguageID: languageID}

	if l.Servers == nil {
		l.Servers = map[string][]string{}
	}

	l.Servers[id] = command

	if ext := filepath.Ext(path); ext != "" {
		if l.Extensions == nil {
			l.Extensions = map[string]FileType{}
		}

		l.Extensions[strings.ToLower(ext)] = fileType

		return
	}

	if l.Files == nil {
		l.Files = map[string]FileType{}
	}

	l.Files[filepath.Base(path)] = fileType
}

func LanguagesPath(userDir string) string { return filepath.Join(userDir, languagesFile) }

func SaveServer(userDir, path string, command []string, languageID string) error {
	var user Languages

	if err := loadUserOverride(userDir, languagesFile, &user); err != nil {
		return err
	}

	user.AddServer(path, command, languageID)

	return save(userDir, languagesFile, user)
}

func EnsureLanguagesFile(userDir string) (string, error) {
	path := LanguagesPath(userDir)

	if _, err := os.Stat(path); err == nil {
		return path, nil
	}

	return path, save(userDir, languagesFile, Languages{Servers: map[string][]string{}})
}
