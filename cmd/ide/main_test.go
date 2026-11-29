package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTargetUsesOnDiskCasing(t *testing.T) {
	dir := t.TempDir()
	real := filepath.Join(dir, "Mixed", "Case")
	os.MkdirAll(real, 0o755)
	os.WriteFile(filepath.Join(real, "Main.go"), nil, 0o644)
	lower := filepath.Join(dir, "mixed", "case", "main.go")
	if _, err := os.Stat(lower); err != nil {
		t.Skip("case-sensitive file system")
	}
	root, file, err := resolveTarget(lower)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(root, "/Mixed/Case") || !strings.HasSuffix(file, "/Mixed/Case/Main.go") {
		t.Fatalf("root %s file %s", root, file)
	}
}

func TestDirectoryTargetHasNoFile(t *testing.T) {
	dir := t.TempDir()
	root, file, err := resolveTarget(dir)
	if err != nil || file != "" || root == "" {
		t.Fatalf("root %q file %q err %v", root, file, err)
	}
}

func TestMissingTargetFails(t *testing.T) {
	if _, _, err := resolveTarget("/definitely/not/here"); err == nil {
		t.Fatal("expected error")
	}
}
