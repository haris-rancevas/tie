package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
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

func TestStartOpensTheTargetWithTheGivenConfig(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n"), 0o644)
	m, err := start(filepath.Join(dir, "main.go"), t.TempDir())

	if err != nil || m == nil {
		t.Fatalf("start failed: %v", err)
	}

	m.Close()

	if _, err := start("/definitely/not/here", t.TempDir()); err == nil {
		t.Fatal("a missing target should fail")
	}

	broken := t.TempDir()
	os.WriteFile(filepath.Join(broken, "settings.json"), []byte("{not json"), 0o644)

	if _, err := start(dir, broken); err == nil {
		t.Fatal("a broken config should fail")
	}
}

func TestUnsupportedTerminalNoticeNamesWhereToOpenTie(t *testing.T) {
	notice := unsupportedNotice(lipgloss.NewRenderer(io.Discard))

	if !strings.Contains(notice, "tie can't run in this terminal") || !strings.Contains(notice, "Open it in Ghostty, cmux or Rex.") || !strings.Contains(notice, ansi.SetHyperlink(repositoryURL)+"GitHub") {
		t.Fatalf("notice %q", notice)
	}
}

func TestHelpAndVersionFlagsAnswerWithoutStartingTheEditor(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		if out, ok := flagOutput([]string{"tie", flag}); !ok || !strings.Contains(out, "Usage:") {
			t.Fatalf("%s should print the usage, got %q", flag, out)
		}
	}

	for _, flag := range []string{"-v", "--version"} {
		if out, ok := flagOutput([]string{"tie", flag}); !ok || out != "tie "+version+"\n" {
			t.Fatalf("%s should print the version, got %q", flag, out)
		}
	}

	if _, ok := flagOutput([]string{"tie", "some/folder"}); ok {
		t.Fatal("a path should open the editor")
	}
}
