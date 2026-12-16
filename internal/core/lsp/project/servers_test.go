package project

import (
	"testing"

	"tie/config"
)

func TestForPath(t *testing.T) {
	if s, ok := ForPath(config.Default().Languages, "a/main.go"); !ok || s.Lang != "go" || s.Cmd[0] != "gopls" {
		t.Fatalf("go: %+v", s)
	}

	if s, _ := ForPath(config.Default().Languages, "x.tsx"); s.Lang != "typescriptreact" || s.ID != "typescript" {
		t.Fatalf("tsx: %+v", s)
	}

	if _, ok := ForPath(config.Default().Languages, "notes.txt"); ok {
		t.Fatal("txt has no server")
	}
}

func TestForPathMatchesWholeFileNames(t *testing.T) {
	languages := config.Languages{
		Servers: map[string][]string{"docker": {"docker-langserver", "--stdio"}},
		Files:   map[string]config.FileType{"Dockerfile": {Server: "docker", LanguageID: "dockerfile"}},
	}

	if s, ok := ForPath(languages, "app/Dockerfile"); !ok || s.Lang != "dockerfile" {
		t.Fatalf("Dockerfile: %+v", s)
	}
}
