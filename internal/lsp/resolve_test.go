package lsp

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectToolsComeBeforePATH(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "node_modules", ".bin")
	os.MkdirAll(bin, 0o755)
	local := filepath.Join(bin, "sh")
	os.WriteFile(local, []byte("#!/bin/sh\n"), 0o755)
	if got, err := Resolve(root, "sh"); err != nil || got != local {
		t.Fatalf("got %q %v, want the project's own %q", got, err, local)
	}
	if got, err := Resolve(t.TempDir(), "sh"); err != nil || got == local {
		t.Fatalf("without a project copy, PATH should be used: %q %v", got, err)
	}
	if _, err := Resolve(root, "ide-test-no-such-program"); err == nil {
		t.Fatal("a program found nowhere should be an error")
	}
}
