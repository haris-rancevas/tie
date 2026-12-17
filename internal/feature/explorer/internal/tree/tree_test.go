package tree

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/core/diag"
	"tie/internal/core/git"
	"tie/internal/ui"
	"tie/internal/ui/icons"
	"tie/internal/ui/theme"
)

func fixture(t *testing.T) string {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "src", "deep"), 0o755)
	os.MkdirAll(filepath.Join(dir, ".git"), 0o755)

	for _, f := range []string{"b.go", "a.md", "src/main.go", ".env"} {
		os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644)
	}

	return dir
}

func names(m *tree) string {
	var out []string

	for _, n := range m.nodes {
		out = append(out, strings.Repeat(">", n.Depth)+filepath.Base(n.Path))
	}

	return strings.Join(out, ",")
}

func TestKeyboardExpandOpenCollapse(t *testing.T) {
	m := newTree(fixture(t), false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	m.key("enter")

	if got := names(m); got != "src,>deep,>main.go,a.md,b.go" {
		t.Fatalf("expand: %s", got)
	}

	m.key("down")
	m.key("down")

	if open := m.key("enter"); filepath.Base(open) != "main.go" {
		t.Fatalf("open: %q", open)
	}

	m.key("left")

	if m.cursor != 0 {
		t.Fatalf("parent: cursor %d", m.cursor)
	}

	m.key("left")

	if got := names(m); got != "src,a.md,b.go" {
		t.Fatalf("collapse: %s", got)
	}
}

func TestMouseRowsAndScroll(t *testing.T) {
	m := newTree(fixture(t), false, config.Default().Keymap.Tree)
	m.setSize(30, 2)

	if m.nodeAt(0) != 0 || m.nodeAt(1) != 1 || m.nodeAt(9) != -1 || m.nodeAt(-1) != -1 {
		t.Fatal("NodeAt mapping")
	}

	m.scroll(5)

	if m.firstVisible != 1 {
		t.Fatalf("scroll clamp: top %d", m.firstVisible)
	}

	if open := m.activate(m.nodeAt(1)); filepath.Base(open) != "b.go" {
		t.Fatalf("click open: %q", open)
	}

	if v := m.view(true); !strings.Contains(v, "b.go") || strings.Contains(v, "src") {
		t.Fatalf("view should show scrolled rows:\n%s", v)
	}
}

func TestTreeKeysComeFromKeymap(t *testing.T) {
	m := newTree(fixture(t), false, map[string]string{"x": "down", "o": "toggleOrOpen"})
	m.setSize(30, 10)
	m.key("x")
	m.key("down")

	if open := m.key("o"); filepath.Base(open) != "a.md" {
		t.Fatalf("custom keys: opened %q", open)
	}
}

func TestPaging(t *testing.T) {
	m := newTree(fixture(t), false, config.Default().Keymap.Tree)
	m.setSize(30, 2)
	m.key("pgdown")

	if m.cursor != 2 {
		t.Fatalf("pgdown cursor %d", m.cursor)
	}

	m.key("pgup")

	if m.cursor != 0 {
		t.Fatalf("pgup cursor %d", m.cursor)
	}
}

func TestLongNamesAreTruncated(t *testing.T) {
	if got := truncate("abcdefgh", 5); got != "abcd…" {
		t.Fatalf("got %q", got)
	}

	if truncate("abc", 0) != "" || truncate("abc", 5) != "abc" {
		t.Fatal("edge cases")
	}
}

func TestRightExpandsThenDoesNothingThenOpensFiles(t *testing.T) {
	m := newTree(fixture(t), false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	m.key("right")
	m.key("right")

	if got := names(m); got != "src,>deep,>main.go,a.md,b.go" {
		t.Fatalf("right twice should leave src expanded: %s", got)
	}

	m.key("down")
	m.key("down")

	if open := m.key("right"); filepath.Base(open) != "main.go" {
		t.Fatalf("right on a file opens it, got %q", open)
	}
}

func TestGitStatusBadgesAndChangedFolders(t *testing.T) {
	dir := fixture(t)
	m := newTree(dir, false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	plainFolder := m.row(0, false)

	if strings.Contains(strings.ToUpper(ansi.Strip(m.view(false))), strings.ToUpper(filepath.Base(dir))) {
		t.Fatal("the project name must not be shown")
	}

	m.setGitStatuses(map[string]git.FileStatus{
		filepath.Join(dir, "a.md"):        git.Modified,
		filepath.Join(dir, "src", "x.go"): git.Untracked,
	})

	if row := m.row(1, false); !strings.HasSuffix(strings.TrimRight(ansi.Strip(row), " "), "M") {
		t.Fatalf("modified file needs an M badge: %q", ansi.Strip(row))
	}

	if m.row(0, false) == plainFolder {
		t.Fatal("folder containing changes should be colored")
	}
}

func TestRevealExpandsParentsAndSelects(t *testing.T) {
	dir := fixture(t)
	m := newTree(dir, false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	m.reveal(filepath.Join(dir, "src", "deep"))

	if names(m) != "src,>deep,>main.go,a.md,b.go" || m.currentPath() != filepath.Join(dir, "src", "deep") {
		t.Fatalf("tree %s current %s", names(m), m.currentPath())
	}

	if m.cursorRow() != 1 {
		t.Fatalf("cursor row %d", m.cursorRow())
	}
}

func TestIgnoredPathsAreHiddenUnlessShown(t *testing.T) {
	dir := fixture(t)
	m := newTree(dir, false, config.Default().Keymap.Tree)
	m.setIgnored(map[string]bool{filepath.Join(dir, "b.go"): true})

	if names(m) != "src,a.md" {
		t.Fatalf("ignored file still listed: %s", names(m))
	}

	m.showIgnored = true
	m.refresh()

	if names(m) != "src,a.md,b.go" {
		t.Fatalf("show ignored: %s", names(m))
	}
}

func TestHiddenAndIgnoredRowsAreDimmed(t *testing.T) {
	dir := fixture(t)
	m := newTree(dir, true, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	m.setIgnored(map[string]bool{filepath.Join(dir, "b.go"): true})
	m.showIgnored = true
	m.refresh()
	row := func(name string) string {
		for i, n := range m.nodes {
			if filepath.Base(n.Path) == name {
				return m.row(i, false)
			}
		}

		t.Fatalf("%s not listed", name)

		return ""
	}

	if !hasItalic(row(".env")) || !hasItalic(row("b.go")) {
		t.Fatal("hidden and ignored files should be italic")
	}

	if hasItalic(row("a.md")) {
		t.Fatal("normal files are not dimmed")
	}
}

var sgr = regexp.MustCompile(`\x1b\[([0-9;]*)m`)

func hasItalic(s string) bool {
	for _, match := range sgr.FindAllStringSubmatch(s, -1) {
		params := strings.Split(match[1], ";")

		for i := 0; i < len(params); i++ {
			if params[i] == "38" || params[i] == "48" {
				i += 4
				continue
			}

			if params[i] == "3" {
				return true
			}
		}
	}

	return false
}

func TestRefreshShowsNewFilesAndKeepsSelection(t *testing.T) {
	dir := fixture(t)
	m := newTree(dir, false, config.Default().Keymap.Tree)
	m.reveal(filepath.Join(dir, "b.go"))
	os.WriteFile(filepath.Join(dir, "a0.txt"), []byte("x"), 0o644)
	m.refresh()

	if got := names(m); got != "src,a.md,a0.txt,b.go" {
		t.Fatalf("got %s", got)
	}

	if filepath.Base(m.currentPath()) != "b.go" {
		t.Fatalf("selection moved to %s", m.currentPath())
	}
}

func TestFilesWithProblemsShowTheCountAndColourTheirFolders(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	dir := fixture(t)
	m := newTree(dir, false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	plainFolder := m.row(0, false)
	m.setGitStatuses(map[string]git.FileStatus{filepath.Join(dir, "b.go"): git.Modified})
	m.setProblems(map[string]diag.ProblemCount{
		filepath.Join(dir, "b.go"):           {Errors: 2, Warnings: 1},
		filepath.Join(dir, "src", "main.go"): {Warnings: 1},
	})

	if row := strings.TrimRight(ansi.Strip(m.row(2, false)), " "); !strings.HasSuffix(row, icons.UI().Errors+" 2 "+icons.UI().Warnings+" 1 M") {
		t.Fatalf("b.go row %q should end with its error and warning counts then the git badge", row)
	}

	row := m.row(2, false)

	for _, part := range []string{
		ui.Count(icons.UI().Errors, "2", theme.ErrorFg, lipgloss.NewStyle()),
		ui.Count(icons.UI().Warnings, "1", theme.WarnFg, lipgloss.NewStyle()),
	} {
		if !strings.Contains(row, part) {
			t.Errorf("b.go row lacks the %q count in its own colour: %q", ansi.Strip(part), row)
		}
	}

	if gitColor, _ := theme.GitStatus(git.Modified.String()); !strings.Contains(row, lipgloss.NewStyle().Foreground(gitColor.GetForeground()).Render("M")) {
		t.Errorf("the git badge keeps its git colour: %q", row)
	}

	if m.row(0, false) == plainFolder {
		t.Fatal("a folder holding a file with problems should be coloured")
	}

	if strings.Contains(ansi.Strip(m.row(0, false)), "1") {
		t.Fatal("folders show colour only, no count")
	}
}

func TestProblemCountsLineUpWhetherOrNotAFileHasAGitBadge(t *testing.T) {
	dir := fixture(t)
	m := newTree(dir, false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	m.setGitStatuses(map[string]git.FileStatus{filepath.Join(dir, "b.go"): git.Modified})
	m.setProblems(map[string]diag.ProblemCount{filepath.Join(dir, "a.md"): {Errors: 1}, filepath.Join(dir, "b.go"): {Errors: 1}})
	column := func(i int) int { return strings.Index(ansi.Strip(m.row(i, false)), icons.UI().Errors) }

	if plain, badged := column(1), column(2); plain != badged {
		t.Fatalf("error count sits at column %d without a git badge and %d with one", plain, badged)
	}
}

func TestCountsOnTheSelectedRowKeepTheSelectionBehindThem(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(termenv.Ascii)
	dir := fixture(t)
	m := newTree(dir, false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	m.setProblems(map[string]diag.ProblemCount{filepath.Join(dir, "src"): {}, filepath.Join(dir, "a.md"): {Errors: 1}})
	m.key("down")

	if row := m.row(1, true); !strings.Contains(row, ui.Count(icons.UI().Errors, "1", theme.ErrorFg, theme.TreeSel)) {
		t.Fatalf("selected row %q", row)
	}
}

func TestOnlyFoldersHaveDisclosureMarks(t *testing.T) {
	m := newTree(fixture(t), false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	check := func(i int, want string) {
		t.Helper()
		row := ansi.Strip(m.row(i, false))
		if strings.TrimRight(row, " ") != want || lipgloss.Width(row) != 30 {
			t.Fatalf("row %q, want %q padded to 30 cells", row, want)
		}
	}
	check(0, " ▸  src")
	check(1, "    a.md")
	m.key("enter")
	check(0, " ▾  src")
	check(2, "      main.go")
}

func TestIndentGuidesShowOnlyWhileThePointerIsOverTheTree(t *testing.T) {
	m := newTree(fixture(t), false, config.Default().Keymap.Tree)
	m.setSize(30, 10)
	m.key("enter")
	nested := ansi.Strip(m.row(2, false))

	if strings.Contains(nested, icons.UI().IndentGuide) {
		t.Fatalf("no guides before the pointer arrives: %q", nested)
	}

	m.pointed = true

	if row := ansi.Strip(m.row(2, false)); !strings.HasPrefix(row, " "+icons.UI().IndentGuide) || lipgloss.Width(row) != lipgloss.Width(nested) {
		t.Fatalf("a guide should sit under the parent's chevron without moving the row: %q", row)
	}
}

func TestAGuideStaysVisibleOnAHighlightedRow(t *testing.T) {
	lipgloss.SetColorProfile(termenv.TrueColor)
	m := newTree(fixture(t), false, config.Default().Keymap.Tree)
	m.pointed = true
	border := lipgloss.NewStyle().Foreground(theme.Border).Render(icons.UI().IndentGuide)

	if guide := m.indent(1, theme.TreeHover, theme.Border); strings.Contains(guide, border) {
		t.Fatalf("a guide drawn in the colour of its row's fill vanishes: %q", guide)
	}
}
