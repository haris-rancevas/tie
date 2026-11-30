package lsp

import (
	"path/filepath"
	"strings"

	"ide/config"
)

type Server struct {
	ID      string
	Lang    string
	Cmd     []string
	Install []string
}

var languages config.Languages

func init() { Configure(config.Default().Languages) }

func Configure(l config.Languages) { languages = l }

func ForPath(path string) (Server, bool) {
	fileType, ok := languages.Extensions[strings.ToLower(filepath.Ext(path))]
	command := languages.Servers[fileType.Server]
	install := languages.Install[fileType.Server]
	return Server{ID: fileType.Server, Lang: fileType.LanguageID, Cmd: command, Install: install}, ok && len(command) > 0
}
