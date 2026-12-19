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
	"github.com/charmbracelet/lipgloss"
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

const usage = `tie, a mouse-friendly terminal IDE

Usage:
  tie [path]       open a folder, or a file in its folder (default: the current folder)

Options:
  -h, --help       show this help
  -v, --version    print the version
`

// flagOutput answers --help and --version before tie checks the terminal, so they work anywhere.
func flagOutput(args []string) (string, bool) {
	if len(args) < 2 {
		return "", false
	}

	switch args[1] {
	case "-h", "--help":
		return usage, true
	case "-v", "--version":
		return "tie " + version + "\n", true
	}

	return "", false
}

func main() {
	if out, ok := flagOutput(os.Args); ok {
		fmt.Print(out)

		return
	}

	err := run()

	switch {
	case errors.Is(err, errUnsupportedTerminal):
		fmt.Fprint(os.Stderr, unsupportedNotice(lipgloss.NewRenderer(os.Stderr)))
		os.Exit(1)
	case err != nil:
		fmt.Fprintln(os.Stderr, "tie:", err)
		os.Exit(1)
	}
}

var errUnsupportedTerminal = errors.New("unsupported terminal")

var supportedTerminals = []string{"Ghostty", "cmux", "Rex"}

const (
	noticeIndent  = 2
	repositoryURL = "https://github.com/haris-rancevas/tie"
)

func unsupportedNotice(r *lipgloss.Renderer) string {
	cfg := config.Default()
	theme.Apply(cfg.Theme)
	muted := r.NewStyle().Foreground(theme.Muted)
	names := make([]string, len(supportedTerminals))

	for i, name := range supportedTerminals {
		names[i] = r.NewStyle().Bold(true).Foreground(theme.Accent).Render(name)
	}

	icon := r.NewStyle().Foreground(theme.WarnFg).Render(cfg.Icons.UI.UnsupportedTerminal)
	title := r.NewStyle().Bold(true).Foreground(theme.Fg).Render("tie can't run in this terminal")
	list := strings.Join(names[:len(names)-1], muted.Render(", ")) + muted.Render(" or ") + names[len(names)-1] + muted.Render(".")
	indent := strings.Repeat(" ", noticeIndent)
	textIndent := indent + strings.Repeat(" ", lipgloss.Width(cfg.Icons.UI.UnsupportedTerminal)+1)

	link := ansi.SetHyperlink(repositoryURL) + r.NewStyle().Underline(true).Foreground(theme.Accent).Render("GitHub") + ansi.ResetHyperlink()
	more := muted.Render("More on ") + link + muted.Render(".")

	return "\n" + indent + icon + " " + title + "\n" + textIndent + muted.Render("Open it in ") + list + "\n" + textIndent + more + "\n\n"
}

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
