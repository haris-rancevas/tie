package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"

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
	arg := "."
	if len(os.Args) > 1 {
		arg = os.Args[1]
	}
	path, err := filepath.Abs(arg)
	if err != nil {
		return err
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	root := path
	if !info.IsDir() {
		root = filepath.Dir(path)
	}
	cfg, err := config.Load(config.UserDir())
	if err != nil {
		return err
	}
	m := app.New(root, systemClipboard{}, cfg)
	if !info.IsDir() {
		m.Open(path)
	}
	_, err = tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseAllMotion()).Run()
	return err
}
