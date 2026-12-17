package routing_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/feature/assist"
	"tie/internal/ui/icons"
)

func TestLSPWithGopls(t *testing.T) {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	src := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(undefinedVar)\n}\n"
	os.WriteFile(path, []byte(src), 0o644)

	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	testkit.Drive(t, m, m.Session.Open(path), func(msg tea.Msg) bool {
		_, ok := msg.(assist.DiagnosticsMsg)

		return ok && m.Docs.Current().ProblemCount().Worst() != 0
	})

	if !strings.Contains(ansi.Strip(m.View()), icons.UI().Running) {
		t.Fatal("no diagnostic marker in view")
	}

	if row := treeRow(m, "main.go"); !strings.Contains(row, icons.UI().Errors+" 1") {
		t.Fatalf("tree row should count main.go's error: %q", row)
	}

	if footer := testkit.StatusLine(m); !strings.Contains(footer, "gopls "+icons.UI().Running) {
		t.Fatalf("footer should name the running server: %q", footer)
	}

	_, cmd := m.Update(tea.MouseMsg{X: m.EditorX() + m.Docs.Current().GutterWidth() + 4 + 5, Y: testkit.EditorY(5), Action: tea.MouseActionMotion, Button: tea.MouseButtonNone})
	testkit.Drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(assist.HoverMsg); return ok })

	if !strings.Contains(ansi.Strip(m.View()), "a ...any") {
		t.Fatalf("no hover popup:\n%s", ansi.Strip(m.View()))
	}

	m.Docs.Current().GoTo(m.Docs.Assist.HoverTarget())
	_, cmd = m.Update(testkit.Key(tea.KeyCtrlD))
	testkit.Drive(t, m, cmd, func(msg tea.Msg) bool { _, ok := msg.(assist.DefinitionMsg); return ok })

	if !strings.HasSuffix(m.Docs.Current().Path, filepath.Join("fmt", "print.go")) {
		t.Fatalf("definition opened %s", m.Docs.Current().Path)
	}

	if line := string(m.Docs.Current().Buf.Lines[m.Docs.Current().Buf.Cursor.Row]); !strings.Contains(line, "func Println") {
		t.Fatalf("cursor not on definition: %q", line)
	}
}

func fakeMissingServer(m *routing.Model, dir string) (path, marker string) {
	marker = filepath.Join(dir, "ran-install")
	m.Cfg.Languages = config.Languages{
		Servers:    map[string][]string{"fake": {"tie-test-no-such-server"}},
		Install:    map[string][]string{"fake": {"touch", marker}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	}

	path = filepath.Join(dir, "x.zz")
	os.WriteFile(path, []byte("x\n"), 0o644)

	return path, marker
}

func TestOpeningFileWithMissingServerAsksInADialog(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path, marker := fakeMissingServer(m, dir)
	testkit.Drive(t, m, m.Session.Open(path), func(tea.Msg) bool { return m.Confirm != nil })
	view := ansi.Strip(m.View())
	unwrapped := strings.NewReplacer("│", "", "▏", "", "▕", "", " ", "", "\n", "").Replace(view)

	if !strings.Contains(view, "tie-test-no-such-server isn't installed") || !strings.Contains(view, "touch") || !strings.Contains(unwrapped, "ran-install") {
		t.Fatalf("dialog should name the server and the command it runs:\n%s", view)
	}

	if strings.Contains(testkit.StatusLine(m), "isn't installed") || strings.Contains(testkit.StatusLine(m), "unavailable") {
		t.Fatalf("the footer should not spell it out: %q", testkit.StatusLine(m))
	}

	_, cmd := m.Update(testkit.Key(tea.KeyRunes, 'y'))
	testkit.Drive(t, m, cmd, func(tea.Msg) bool { return strings.Contains(m.Status, "isn't on your PATH") })

	if !testkit.Exists(marker) || m.Confirm != nil {
		t.Fatal("y should close the dialog and run the install command")
	}
}

func TestDismissedInstallCanBeReopenedFromTheFooter(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path, _ := fakeMissingServer(m, dir)
	testkit.Drive(t, m, m.Session.Open(path), func(tea.Msg) bool { return m.Confirm != nil })
	m.Update(testkit.Key(tea.KeyRunes, 'n'))

	if m.Confirm != nil {
		t.Fatal("n should dismiss the dialog")
	}

	clickServer(m, "tie-test-no-such-server")

	if m.Confirm == nil {
		t.Fatal("clicking the missing server in the footer should offer the install again")
	}
}

func TestInstallDialogStaysCenteredWhenTheWindowResizes(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path, _ := fakeMissingServer(m, dir)
	testkit.Drive(t, m, m.Session.Open(path), func(tea.Msg) bool { return m.Confirm != nil })
	m.Update(tea.WindowSizeMsg{Width: 160, Height: 40})
	x, y := m.Confirm.Position()
	box := m.Confirm.View()

	if x != (160-lipgloss.Width(box))/2 || y != (40-lipgloss.Height(box))/2 {
		t.Fatalf("dialog at %d,%d is not centered in 160x40", x, y)
	}
}

func TestClickingAFailedServerExplainsWhyAndOffersARetry(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Cfg.Languages = config.Languages{
		Servers:    map[string][]string{"fake": {"sh", "-c", "echo 'Could not find a valid TypeScript installation' >&2; exit 1"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	}

	path := filepath.Join(dir, "x.zz")
	os.WriteFile(path, []byte("x\n"), 0o644)
	testkit.Drive(t, m, m.Session.Open(path), func(tea.Msg) bool { _, failed := m.Docs.Assist.Failure(m.Docs.Current()); return failed })
	clickServer(m, "sh")

	if m.Confirm == nil || !strings.Contains(ansi.Strip(m.View()), "sh couldn't start") {
		t.Fatalf("clicking the red dot should explain the failure:\n%s", ansi.Strip(m.View()))
	}

	_, cmd := m.Update(testkit.Key(tea.KeyRunes, 'y'))

	if cmd == nil || m.Confirm != nil {
		t.Fatal("y should close the dialog and start the server again")
	}

	testkit.Drive(t, m, cmd, func(tea.Msg) bool { _, failed := m.Docs.Assist.Failure(m.Docs.Current()); return failed })

	if !strings.Contains(testkit.ScreenText(m), icons.UI().Errors+" Couldn't restart sh") {
		t.Fatalf("a retry that fails again should say so:\n%s", testkit.ScreenText(m))
	}
}

func treeRow(m *routing.Model, name string) string {
	for _, line := range testkit.ScreenLines(m) {
		if sidebar, _, split := strings.Cut(line, "│"); split && strings.Contains(sidebar, name) {
			return sidebar
		}
	}

	return ""
}

func TestTypeScriptReportsErrorsWithoutTypeScriptInTheProject(t *testing.T) {
	if _, err := exec.LookPath("typescript-language-server"); err != nil || testing.Short() {
		t.Skip("typescript-language-server not installed")
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "a.ts")
	os.WriteFile(path, []byte("const x: number = \"s\";\n"), 0o644)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	defer m.Close()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 12})
	testkit.Drive(t, m, m.Session.Open(path), func(msg tea.Msg) bool {
		_, ok := msg.(assist.DiagnosticsMsg)

		return ok && m.Docs.Current().ProblemCount().Worst() != 0
	})
}

func runningGopls(t *testing.T) *routing.Model {
	if _, err := exec.LookPath("gopls"); err != nil || testing.Short() {
		t.Skip("gopls not installed")
	}

	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n\ngo 1.21\n"), 0o644)
	path := filepath.Join(dir, "main.go")
	os.WriteFile(path, []byte("package main\n\nfunc main() {}\n"), 0o644)
	m := routing.New(dir, &testkit.FakeClip{}, config.Default())
	t.Cleanup(m.Close)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	testkit.Drive(t, m, m.Session.Open(path), func(tea.Msg) bool { return m.Docs.Assist.Running(m.Docs.Current()) })

	return m
}

func TestARunningServerIsRestartedFromAPopupAndSaysWhenItIsBack(t *testing.T) {
	m := runningGopls(t)
	clickServer(m, "gopls")

	if !strings.Contains(testkit.ScreenText(m), "Restart") {
		t.Fatalf("clicking LSP should offer a restart:\n%s", testkit.ScreenText(m))
	}

	cmd := testkit.ClickText(t, m, "Restart")

	if m.Docs.Assist.Running(m.Docs.Current()) || !strings.Contains(testkit.ScreenText(m), "Restarting gopls") {
		t.Fatalf("restart should begin and say so:\n%s", testkit.ScreenText(m))
	}

	testkit.Drive(t, m, cmd, func(tea.Msg) bool { return m.Docs.Assist.Running(m.Docs.Current()) })

	if !strings.Contains(testkit.ScreenText(m), icons.UI().Check+" Restarted gopls") {
		t.Fatalf("the server is back, so tie should say it restarted:\n%s", testkit.ScreenText(m))
	}
}

func TestProjectUsesItsConfiguredLanguageServer(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Default()
	cfg.Languages.Servers = map[string][]string{}
	m := routing.New(dir, &testkit.FakeClip{}, cfg)
	t.Cleanup(m.Close)
	path := filepath.Join(dir, "example.go")

	if err := os.WriteFile(path, []byte("package example"), 0o644); err != nil {
		t.Fatal(err)
	}

	m.Session.Open(path)

	if name := m.Docs.Assist.Name(m.Docs.Current()); name != "" {
		t.Fatalf("a server started despite the empty server list: %s", name)
	}
}

func TestAFileWithoutAServerCanGetOneFromTheFooter(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Cfg.Dir = t.TempDir()
	path := filepath.Join(dir, "Dockerfile")
	os.WriteFile(path, []byte("FROM scratch\n"), 0o644)
	m.Session.Open(path)
	clickServer(m, "LSP")

	if !strings.Contains(testkit.ScreenText(m), "No language server for Dockerfile files") {
		t.Fatalf("clicking the dim dot should offer a server:\n%s", testkit.ScreenText(m))
	}

	m.Update(testkit.Key(tea.KeyEnter))
	testkit.TypeInto(m, "tie-test-docker-ls --stdio")
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(testkit.Key(tea.KeyEnter))

	if got := m.Docs.Assist.Name(m.Docs.Current()); got != "tie-test-docker-ls" {
		t.Fatalf("the new server should run for the file, got %q", got)
	}

	saved, err := config.Load(m.Cfg.Dir)

	if err != nil || saved.Languages.Files["Dockerfile"].Server != "tie-test-docker-ls" || saved.Languages.Servers["tie-test-docker-ls"][1] != "--stdio" {
		t.Fatalf("the server should be saved in languages.json: %v %+v", err, saved.Languages.Files)
	}
}

func TestTheServerDialogOpensLanguagesJSON(t *testing.T) {
	m, _, _ := testkit.Setup(t)
	m.Cfg.Dir = t.TempDir()
	m.Update(testkit.Key(tea.KeyEnter))
	clickServer(m, "LSP")
	testkit.ClickText(t, m, "Edit languages.json")

	if got := m.Docs.Current().Path; got != config.LanguagesPath(m.Cfg.Dir) {
		t.Fatalf("expected languages.json to open, got %s", got)
	}
}

func clickServer(m *routing.Model, label string) {
	line := testkit.StatusLine(m)
	x := len([]rune(line[:strings.LastIndex(line, label)]))
	m.Update(testkit.MouseAt(x, m.H-1, tea.MouseActionPress, tea.MouseButtonLeft))
}

func TestAFailedServerCanBeReplacedFromItsDialog(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	m.Cfg.Dir = t.TempDir()
	m.Cfg.Languages = config.Languages{
		Servers:    map[string][]string{"fake": {"sh", "-c", "exit 1"}},
		Extensions: map[string]config.FileType{".zz": {Server: "fake", LanguageID: "zz"}},
	}

	path := filepath.Join(dir, "x.zz")
	os.WriteFile(path, []byte("x\n"), 0o644)
	testkit.Drive(t, m, m.Session.Open(path), func(tea.Msg) bool { _, failed := m.Docs.Assist.Failure(m.Docs.Current()); return failed })
	clickServer(m, "sh")
	testkit.ClickText(t, m, "Use another server")

	if !strings.Contains(testkit.StatusLine(m), "sh -c exit 1") {
		t.Fatalf("the prompt should start from the current command: %q", testkit.StatusLine(m))
	}

	for range len("sh -c exit 1") {
		m.Update(testkit.Key(tea.KeyBackspace))
	}

	testkit.TypeInto(m, "tie-test-zz-ls")
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(testkit.Key(tea.KeyEnter))
	e := m.Docs.Current()

	if _, failed := m.Docs.Assist.Failure(e); failed || m.Docs.Assist.Name(e) != "tie-test-zz-ls" {
		t.Fatalf("the new server should replace the failed one, got %q", m.Docs.Assist.Name(e))
	}
}

func TestARunningServerCanBeReplacedFromItsPopup(t *testing.T) {
	m := runningGopls(t)
	m.Cfg.Dir = t.TempDir()
	clickServer(m, "gopls")
	testkit.ClickText(t, m, "Replace")

	for range len("gopls") {
		m.Update(testkit.Key(tea.KeyBackspace))
	}

	testkit.TypeInto(m, "tie-test-go-ls")
	m.Update(testkit.Key(tea.KeyEnter))
	m.Update(testkit.Key(tea.KeyEnter))
	e := m.Docs.Current()

	if m.Docs.Assist.Running(e) || m.Docs.Assist.Name(e) != "tie-test-go-ls" {
		t.Fatalf("gopls should stop and the new server take over, got %q", m.Docs.Assist.Name(e))
	}
}
