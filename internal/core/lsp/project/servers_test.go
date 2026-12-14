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
