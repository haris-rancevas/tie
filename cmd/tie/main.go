package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/atotto/clipboard"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/app"
	"tie/internal/ui/media"
	"tie/internal/ui/pointer"
	"tie/internal/ui/theme"
)

var version = "dev"

const cores = 2

type systemClipboard struct{}

func (systemClipboard) ReadAll() (string, error) { return clipboard.ReadAll() }
func (systemClipboard) WriteAll(s string) error  { return clipboard.WriteAll(s) }

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "tie:", err)
		os.Exit(1)
	}
}

var errUnsupportedTerminal = errors.New("this terminal is not supported. tie draws with Kitty graphics, so open it in Ghostty, cmux, Rex or Kitty")

func run() error {
	if !media.SupportedTerminal(os.Getenv) {
		return errUnsupportedTerminal
	}

	runtime.GOMAXPROCS(cores)
	theme.SetTerminalBackground(terminalBackground())
	m, err := start(argOrCurrentDir(), config.UserDir())

	if err != nil {
		return err
	}

	defer m.Close()
	m.SetVersion(version)
	throttle := pointer.NewThrottle()
	program := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseAllMotion(), tea.WithReportFocus(), tea.WithFilter(throttle.Filter), tea.WithOutput(media.Screen()))
	throttle.Attach(program.Send)
	media.OnFrame(func() { program.Send(media.FrameShown{}) })
	_, err = program.Run()
	fmt.Print(ansi.SetPointerShape(""))

	return err
}

// terminalBackground asks the terminal for its background, so fills can be mixed over it.
func terminalBackground() string {
	color := termenv.NewOutput(os.Stdout).BackgroundColor()

	if _, unknown := color.(termenv.NoColor); unknown {
		return ""
	}

	return termenv.ConvertToRGB(color).Hex()
}

func start(target, configDir string) (app.Model, error) {
	root, file, err := resolveTarget(target)

	if err != nil {
		return nil, err
	}

	cfg, err := config.Load(configDir)

	if err != nil {
		return nil, err
	}

	m := app.New(root, systemClipboard{}, cfg)

	m.OpenOnStart(file)

	return m, nil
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
