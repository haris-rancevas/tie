package workspace_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"tie/internal/app/internal/routing"
	"tie/internal/app/internal/testkit"
	"tie/internal/ui/icons"
)

func openMarkdown(t *testing.T, text string) *routing.Model {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "README.md")
	os.WriteFile(path, []byte(text), 0o644)
	m.Session.Open(path)
	m.Update(testkit.Key(tea.KeyCtrlE))
	m.View()

	return m
}

func TestMarkdownOpensAsCodeAndTogglesToRendered(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "README.md")
	os.WriteFile(path, []byte("# Title\n\nSome **bold** words.\n"), 0o644)
	m.Session.Open(path)

	if !strings.Contains(testkit.ScreenText(m), "# Title") {
		t.Fatalf("markdown should open as code:\n%s", testkit.ScreenText(m))
	}

	m.Update(testkit.Key(tea.KeyCtrlE))

	if strings.Contains(testkit.ScreenText(m), "# Title") || strings.Contains(testkit.ScreenText(m), "**bold**") || !strings.Contains(testkit.ScreenText(m), "Title") {
		t.Fatalf("toggling should show it rendered:\n%s", testkit.ScreenText(m))
	}

	m.Update(testkit.Key(tea.KeyCtrlE))

	if !strings.Contains(testkit.ScreenText(m), "# Title") {
		t.Fatal("toggling again returns to the code")
	}
}

func TestJSONOpensPrettyPrinted(t *testing.T) {
	m, dir, _ := testkit.Setup(t)
	path := filepath.Join(dir, "data.json")
	os.WriteFile(path, []byte(`{"name":"tie","tags":["go"]}`), 0o644)
	m.Session.Open(path)
	m.Update(testkit.Key(tea.KeyCtrlE))

	if text := testkit.ScreenText(m); strings.Contains(text, `{"name"`) || !strings.Contains(text, `"name": "tie"`) {
		t.Fatalf("json should open as an indented preview:\n%s", text)
	}
}

func TestHeaderOffersCodeAndPreviewOnlyForMarkdown(t *testing.T) {
	m := openMarkdown(t, "# Title\n")
	header := testkit.ScreenLines(m)[0]
	x := strings.Index(header, icons.UI().Code)
	previewAt := strings.Index(header, icons.UI().Preview)

	if x < 0 || previewAt < 0 || previewAt < x {
		t.Fatalf("header should show Code then Preview: %q", header)
	}

	m.Update(testkit.Click(len([]rune(header[:x]))+1, 0))

	if !strings.Contains(testkit.ScreenText(m), "# Title") {
		t.Fatal("clicking Code should switch to the code")
	}

	m.Session.Open(filepath.Join(m.Root, "a.txt"))
	m.View()

	if strings.Contains(testkit.ScreenLines(m)[0], icons.UI().Preview) {
		t.Fatal("non-markdown files have no preview switch")
	}
}

func TestPreviewIsReadOnlyAndScrolls(t *testing.T) {
	m := openMarkdown(t, "# Top\n\n"+strings.Repeat("paragraph\n\n", 40))
	m.Update(testkit.Key(tea.KeyRunes, 'x'))

	if strings.HasPrefix(m.Docs.Current().Buf.String(), "x") {
		t.Fatal("typing must not edit the file in preview")
	}

	for range 5 {
		m.Update(testkit.Key(tea.KeyPgDown))
	}

	if strings.Contains(testkit.ScreenText(m), "Top") {
		t.Fatal("page down should scroll the preview")
	}

	m.Update(testkit.MouseAt(m.EditorX()+5, testkit.EditorY(2), tea.MouseActionPress, tea.MouseButtonWheelUp))

	for range 40 {
		m.Update(testkit.MouseAt(m.EditorX()+5, testkit.EditorY(2), tea.MouseActionPress, tea.MouseButtonWheelUp))
	}

	if !strings.Contains(testkit.ScreenText(m), "Top") {
		t.Fatal("wheel up should scroll back to the top")
	}
}

func TestClickingAFileLinkInThePreviewOpensIt(t *testing.T) {
	m := openMarkdown(t, "Read [the guide](./guide.md) first.\n")
	os.WriteFile(filepath.Join(m.Root, "guide.md"), []byte("# Guide\n"), 0o644)
	m.Update(testkit.Click(testkit.LinkCell(t, m, "the guide")))

	if filepath.Base(m.Docs.Current().Path) != "guide.md" {
		t.Fatalf("opened %s", m.Docs.Current().Path)
	}
}

func TestClickingAWebLinkOpensTheBrowser(t *testing.T) {
	m := openMarkdown(t, "Visit [the site](https://example.com/docs).\n")
	var opened string
	m.Session.Launch = func(target string) error { opened = target; return nil }
	x, y := testkit.LinkCell(t, m, "the site")
	m.Update(testkit.MouseAt(x, y, tea.MouseActionMotion, tea.MouseButtonNone))

	m.Update(testkit.Click(x, y))

	if opened != "https://example.com/docs" {
		t.Fatalf("launched %q", opened)
	}
}

func TestPreviewSwitchSitsTwoColumnsFromTheEdge(t *testing.T) {
	m := openMarkdown(t, "# Hi\n")

	if top := testkit.ScreenLines(m)[0]; !strings.HasSuffix(top, icons.UI().Preview+"    ") {
		t.Fatalf("the preview button should end two columns from the edge: %q", top[max(0, len(top)-20):])
	}
}

func TestCopyButtonOnACodeBlockCopiesItsCode(t *testing.T) {
	m, dir, clip := testkit.Setup(t)
	path := filepath.Join(dir, "notes.md")
	os.WriteFile(path, []byte("Intro.\n\n```sh\nmake install\n```\n"), 0o644)
	m.Session.Open(path)
	m.Update(testkit.Key(tea.KeyCtrlE))

	for y, line := range testkit.ScreenLines(m) {
		if x := strings.Index(line, icons.UI().Copy); x >= 0 && strings.Contains(line, " sh ") {
			m.Update(testkit.MouseAt(len([]rune(line[:x])), y, tea.MouseActionPress, tea.MouseButtonLeft))

			if strings.TrimSpace(clip.Text) != "make install" {
				t.Fatalf("clipboard %q", clip.Text)
			}

			if screen := strings.Join(testkit.ScreenLines(m), "\n"); !strings.Contains(screen, icons.UI().Copied) || m.Toast.Visible() {
				t.Fatalf("the button should show it copied, without a toast:\n%s", screen)
			}

			return
		}
	}

	t.Fatalf("no copy button on screen:\n%s", strings.Join(testkit.ScreenLines(m), "\n"))
}

func TestCtrlCCopiesTextSelectedInThePreview(t *testing.T) {
	m, dir, clip := testkit.Setup(t)
	path := filepath.Join(dir, "notes.md")
	os.WriteFile(path, []byte("Copy these words please.\n"), 0o644)
	m.Session.Open(path)

	for y, line := range testkit.ScreenLines(m) {
		if x := strings.Index(line, "these"); x >= 0 {
			from := len([]rune(line[:x]))
			m.Update(testkit.MouseAt(from, y, tea.MouseActionPress, tea.MouseButtonLeft))
			m.Update(testkit.MouseAt(from+len("these words"), y, tea.MouseActionMotion, tea.MouseButtonLeft))
			m.Update(testkit.MouseAt(from+len("these words"), y, tea.MouseActionRelease, tea.MouseButtonLeft))
			m.Update(testkit.Key(tea.KeyCtrlC))

			if clip.Text != "these words" {
				t.Fatalf("clipboard %q", clip.Text)
			}

			return
		}
	}

	t.Fatal("text not on screen")
}
