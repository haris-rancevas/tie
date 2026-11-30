package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"ide/config"
	"ide/internal/app"
)

type systemClipboard struct{}

func (systemClipboard) ReadAll() (string, error) { return clipboard.ReadAll() }
func (systemClipboard) WriteAll(s string) error  { return clipboard.WriteAll(s) }

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ide:", err)
		os.Exit(1)
	}
}

func run() error {
	root, file, err := resolveTarget(argOrCurrentDir())
	if err != nil {
		return err
	}
	cfg, err := config.Load(config.UserDir())
	if err != nil {
		return err
	}
	m := app.New(root, systemClipboard{}, cfg)
	defer m.Close()
	m.OpenOnStart(file)
	_, err = tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseAllMotion()).Run()
	fmt.Print(ansi.SetPointerShape(""))
	return err
}

func argOrCurrentDir() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	return "."
}

func resolveTarget(arg string) (root, file string, err error) {
	abs, err := filepath.Abs(arg)
	if err != nil {
		return "", "", err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", "", err
	}
	path := onDiskCasing(abs)
	if info.IsDir() {
		return path, "", nil
	}
	return filepath.Dir(path), path, nil
}

func onDiskCasing(path string) string {
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	parent = onDiskCasing(parent)
	return filepath.Join(parent, entryNamed(parent, filepath.Base(path)))
}

func entryNamed(dir, name string) string {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.EqualFold(e.Name(), name) {
			return e.Name()
		}
	}
	return name
}
