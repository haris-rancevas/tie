package panel

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/config"
	"tie/internal/ui"
	"tie/internal/ui/icons"
)

const panelWidth, panelHeight = PageWidth, 60

func open(t *testing.T) *Model {
	t.Helper()
	p := New(config.Default(), map[string][]string{"syntaxThemes": {"auto", "dracula", "monokai"}})
	p.View(panelWidth, panelHeight, true)

	return p
}

func screen(p *Model) []string {
	return strings.Split(ansi.Strip(p.View(panelWidth, panelHeight, true)), "\n")
}

func shows(p *Model, text string) bool {
	return strings.Contains(strings.Join(screen(p), "\n"), text)
}

func click(t *testing.T, p *Model, text string) bool {
	t.Helper()

	for y, line := range screen(p) {
		if i := strings.Index(line, text); i >= 0 {
			x := ansi.StringWidth(line[:i])

			return p.Update(tea.MouseMsg{X: x, Y: y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})
		}
	}

	t.Fatalf("%q not on screen:\n%s", text, strings.Join(screen(p), "\n"))

	return false
}

func press(p *Model, keys ...tea.KeyMsg) (changed bool) {
	for _, k := range keys {
		changed = p.Update(k) || changed
		p.View(panelWidth, panelHeight, true)
	}

	return changed
}

func key(k tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: k} }

func TestPageShowsOnlyTheSelectedSection(t *testing.T) {
	p := open(t)

	for _, want := range []string{"Appearance", "Syntax theme", dropdownLabel("auto")} {
		if !shows(p, want) {
			t.Errorf("missing %q", want)
		}
	}

	if shows(p, "Tab width") {
		t.Error("the Editor section should not show while Appearance is selected")
	}

	press(p, key(tea.KeyDown), key(tea.KeyDown))

	if !shows(p, "Tab width") || shows(p, "Syntax theme") {
		t.Fatal("moving past the last setting should turn to the next section")
	}
}

func TestSectionListSelectsASection(t *testing.T) {
	p := open(t)
	sections := ansi.Strip(p.SectionsView(panelWidth, 10))

	if !strings.Contains(sections, "Keybindings") || !strings.Contains(sections, "Updates") {
		t.Fatalf("sections:\n%s", sections)
	}

	p.SelectSection(len(p.schema.Categories) - 1)

	if !shows(p, "Global keys") || !shows(p, "Go to definition") {
		t.Fatal("keybindings section should list readable action names")
	}
}

func openKeybindings(t *testing.T) *Model {
	t.Helper()
	p := open(t)
	p.SelectSection(len(p.schema.Categories) - 1)
	p.View(panelWidth, panelHeight, true)

	return p
}

func TestEverySettingShowsItsDescriptionWithARuleBetween(t *testing.T) {
	p := open(t)
	p.SelectSection(1)

	if !shows(p, "How many columns") || !shows(p, "How long the pointer") {
		t.Fatal("all descriptions should show without selecting")
	}

	lines := screen(p)
	hover := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Hover delay") })

	if !strings.Contains(lines[hover-1], icons.UI().Rule) || strings.TrimSpace(lines[hover-2]) == "" {
		t.Fatalf("settings should be separated by just a faint rule:\n%s", strings.Join(lines, "\n"))
	}
}

func TestRightArrowChangesTheValueImmediately(t *testing.T) {
	p := open(t)
	press(p, key(tea.KeyDown))

	if !press(p, key(tea.KeyRight)) || p.Settings().SyntaxTheme != "dracula" {
		t.Fatalf("syntax theme %q", p.Settings().SyntaxTheme)
	}
}

func TestToggleShowsOnOff(t *testing.T) {
	p := open(t)
	before := p.Settings().ShowHiddenFiles
	press(p, key(tea.KeyDown))

	for p.rows()[p.selected].item.Key != "showHiddenFiles" {
		press(p, key(tea.KeyDown))
	}

	press(p, key(tea.KeySpace))
	want := map[bool]string{true: "‹ on ›", false: "‹ off ›"}[!before]

	if p.Settings().ShowHiddenFiles == before || !strings.Contains(selectedLine(p), want) {
		t.Fatalf("toggle not flipped: %q", selectedLine(p))
	}
}

func selectedLine(p *Model) string {
	for i, l := range p.lines {
		if l.row == p.selected && l.value {
			return screen(p)[i-p.top]
		}
	}

	return screen(p)[p.selectedLineIndex()]
}

func TestClickingToggleArrowsFlipsIt(t *testing.T) {
	p := open(t)
	p.SelectSection(3)
	p.View(panelWidth, panelHeight, true)
	before := p.Settings().ShowHiddenFiles

	if !click(t, p, "›") || p.Settings().ShowHiddenFiles == before {
		t.Fatal("› should flip the toggle")
	}
}

func TestChoiceOpensADropdownThatPreviewsLiveAndEscReverts(t *testing.T) {
	p := open(t)
	click(t, p, dropdownLabel("auto"))
	box, _, _, open := p.Dropdown()

	if !open || !strings.Contains(ansi.Strip(box), "dracula") || !strings.Contains(ansi.Strip(box), "monokai") {
		t.Fatalf("clicking the value should open its choices:\n%s", box)
	}

	if !press(p, key(tea.KeyDown)) || p.Settings().SyntaxTheme != "dracula" {
		t.Fatalf("moving through choices should apply them live, got %q", p.Settings().SyntaxTheme)
	}

	if !press(p, key(tea.KeyEsc)) || p.Settings().SyntaxTheme != "auto" || p.Choosing() || p.Closed() {
		t.Fatalf("esc should close the dropdown and restore, got %q", p.Settings().SyntaxTheme)
	}

	click(t, p, dropdownLabel("auto"))
	press(p, key(tea.KeyDown), key(tea.KeyEnter))

	if p.Settings().SyntaxTheme != "dracula" || p.Choosing() {
		t.Fatal("enter should keep the choice")
	}
}

func TestValueColumnDoesNotMoveWhenTheValueChanges(t *testing.T) {
	p := open(t)
	before := strings.Join(screen(p), "\n")
	press(p, key(tea.KeyDown), key(tea.KeyRight))
	after := strings.Join(screen(p), "\n")
	descriptionAt := func(s string) int {
		for _, l := range strings.Split(s, "\n") {
			if i := strings.Index(l, "Color scheme used"); i >= 0 {
				return len(strings.TrimRight(l, " "))
			}
		}

		return -1
	}

	if descriptionAt(before) < 0 || p.Settings().SyntaxTheme != "dracula" || descriptionAt(before) != descriptionAt(after) {
		t.Fatal("descriptions should not re-wrap when a value changes")
	}
}

func TestEscCloses(t *testing.T) {
	p := open(t)
	press(p, key(tea.KeyEsc))

	if !p.Closed() {
		t.Fatal("esc should close the panel")
	}
}

func TestSelectionScrollsIntoView(t *testing.T) {
	p := open(t)

	for range 40 {
		p.Update(key(tea.KeyDown))
	}

	lines := strings.Split(ansi.Strip(p.View(panelWidth, 8, true)), "\n")

	if len(lines) != 8 || p.selectedLineIndex() >= 8 {
		t.Fatalf("selected line %d not inside 8 rows", p.selectedLineIndex())
	}
}

func TestRecordingANewKeybinding(t *testing.T) {
	p := openKeybindings(t)
	click(t, p, "Go to definition")

	if !p.Recording() || !shows(p, "Press the new key") {
		t.Fatal("clicking a binding should start recording")
	}

	if !press(p, key(tea.KeyCtrlT)) {
		t.Fatal("recording should report a change")
	}

	global := p.Keymap().Global

	if global["ctrl+t"] != "goToDefinition" || global["ctrl+d"] != "" {
		t.Fatalf("global keymap %v", global)
	}
}

func TestClickBindingCyclesItsModifier(t *testing.T) {
	p := openKeybindings(t)

	for !strings.Contains(selectedLine(p), "ctrl+click") {
		press(p, key(tea.KeyDown))
	}

	if !press(p, key(tea.KeyRight)) || p.Keymap().Editor["alt+click"] != "goToDefinition" || p.Keymap().Editor["ctrl+click"] != "" {
		t.Fatalf("editor keymap %v", p.Keymap().Editor)
	}
}

func TestOptionsOfferEveryChoiceAndApplyThem(t *testing.T) {
	p := open(t)
	labels := map[string]Option{}

	for _, option := range p.Options() {
		labels[option.Label] = option
	}

	monokai, ok := labels["Syntax theme: monokai"]

	if !ok || labels["Tab width: 2"].Key != "tabWidth" || labels["Largest file to open: 16 MB"].Key != "maxFileBytes" {
		t.Fatalf("options %v", labels)
	}

	if p.With(monokai.Key, monokai.Value).SyntaxTheme != "monokai" {
		t.Fatal("applying an option should change the setting")
	}
}

func TestValueSitsBesideItsLabelAndDescriptionBlock(t *testing.T) {
	p := open(t)
	p.SelectSection(1)
	lines := screen(p)
	label := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Hover delay") })
	descriptionEnd := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Double-click speed") }) - 2
	value := label + slices.IndexFunc(lines[label:], func(l string) bool { return strings.Contains(l, "400 ms") })

	if value < label || value > descriptionEnd {
		t.Fatalf("value row %d should be within the block %d..%d:\n%s", value, label, descriptionEnd, strings.Join(lines, "\n"))
	}

	valueColumn := len([]rune(lines[value][:strings.Index(lines[value], "400 ms")]))

	for _, l := range lines[label : descriptionEnd+1] {
		if text := strings.TrimRight(l, " "); len([]rune(text)) > valueColumn && !strings.Contains(l, "400 ms") {
			t.Fatalf("description runs under the value: %q", l)
		}
	}
}

func TestNothingIsSelectedUntilTheUserMoves(t *testing.T) {
	p := open(t)

	if p.hasSelection() || press(p, key(tea.KeyRight)) {
		t.Fatal("opening settings should not select or change anything")
	}

	p.SelectSection(1)

	if p.hasSelection() {
		t.Fatal("switching sections should not select an item")
	}

	press(p, key(tea.KeyDown))

	if !p.hasSelection() || p.rows()[p.selected].item.Key != "tabWidth" {
		t.Fatal("down should select the first item of the shown section")
	}
}

func TestKeybindingsAreSpacedAndAlignedWithTheirGroup(t *testing.T) {
	p := openKeybindings(t)
	lines := screen(p)
	group := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Global keys") })
	first := group + 1 + itemGap

	if strings.TrimSpace(lines[group+1]) != "" || !strings.Contains(lines[first+1], icons.UI().Rule) {
		t.Fatalf("expected a blank line under the group and a faint rule between keys:\n%s", strings.Join(lines[group:first+3], "\n"))
	}

	titleIndent := strings.Index(lines[group], "Global")
	itemIndent := len(lines[first]) - len(strings.TrimLeft(lines[first], " "))

	if itemIndent != titleIndent || strings.HasSuffix(lines[first], " ") {
		t.Fatalf("keys should align with their group title and end flush right: %q under %q", lines[first], lines[group])
	}
}

func TestSelectingASectionOutsideTheListIsIgnored(t *testing.T) {
	p := open(t)

	for _, section := range []int{-1, len(p.schema.Categories), len(p.schema.Categories) + 5} {
		p.SelectSection(section)
		p.View(panelWidth, panelHeight, true)
	}

	if p.section() != 0 {
		t.Fatalf("section %d", p.section())
	}
}

func TestNarrowPagesStackTheDescriptionUnderTheTitleAndValue(t *testing.T) {
	p := open(t)
	const narrow = 40
	lines := strings.Split(ansi.Strip(p.View(narrow, panelHeight, true)), "\n")
	title := slices.IndexFunc(lines, func(l string) bool { return strings.Contains(l, "Syntax theme") })

	if !strings.Contains(lines[title], "auto") {
		t.Fatalf("value should share the title line when narrow: %q", lines[title])
	}

	if !strings.Contains(strings.Join(lines, "\n"), "Color scheme used to highlight") {
		t.Fatalf("description should wrap at full width:\n%s", strings.Join(lines, "\n"))
	}
}

func TestWheelScrollsThePage(t *testing.T) {
	p := openKeybindings(t)
	before := screenIn(p, 10)
	p.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	if screenIn(p, 10) == before {
		t.Fatal("wheel down should scroll")
	}

	p.Update(tea.MouseMsg{Button: tea.MouseButtonWheelUp, Action: tea.MouseActionPress})
	if got := screenIn(p, 10); got != before {
		t.Fatalf("wheel up should restore the first page: %q", got)
	}
}

func openUpdates(t *testing.T, changelog []string) *Model {
	t.Helper()
	cfg := config.Default()
	cfg.Changelog = nil

	if changelog != nil {
		cfg.Changelog = []config.Release{{Version: "v1.2.2", Changes: changelog}}
	}

	p := New(cfg, nil)
	p.SetVersion("v1.2.2")
	p.SelectSection(slices.IndexFunc(cfg.Schema.Categories, func(c config.SettingCategory) bool { return c.Name == "Updates" }))
	p.View(panelWidth, panelHeight, true)

	return p
}

func lineIndex(p *Model, text string) int {
	return slices.IndexFunc(screen(p), func(l string) bool { return strings.Contains(l, text) })
}

func TestUpdatesShowsTheVersion(t *testing.T) {
	p := openUpdates(t, nil)

	if !shows(p, "Version v1.2.2") {
		t.Fatalf("version missing:\n%s", strings.Join(screen(p), "\n"))
	}
}

const sectionsWidth = 22

func TestTheRunningVersionSitsAtTheBottomOfTheSections(t *testing.T) {
	p := openUpdates(t, nil)
	rows := strings.Split(ansi.Strip(p.SectionsView(sectionsWidth, panelHeight)), "\n")

	if last := strings.TrimSpace(rows[len(rows)-1]); last != "v1.2.2" {
		t.Fatalf("the last sections row should be the version, got %q", last)
	}
}

func TestUpdatesKeepsEarlierVersionsBelowTheNewest(t *testing.T) {
	cfg := config.Default()
	cfg.Changelog = []config.Release{{Version: "v1.3.2", Changes: []string{"Newer"}}, {Version: "v1.3.0", Changes: []string{"Older"}}}
	p := New(cfg, nil)
	p.SelectSection(slices.IndexFunc(cfg.Schema.Categories, func(c config.SettingCategory) bool { return c.Name == "Updates" }))
	p.View(panelWidth, panelHeight, true)
	newest, newer, older, oldest := lineIndex(p, "Version v1.3.2"), lineIndex(p, "Newer"), lineIndex(p, "Older"), lineIndex(p, "Version v1.3.0")

	if newest < 0 || !(newest < newer && newer < oldest && oldest < older) {
		t.Fatalf("each version should head its own changes, newest first:\n%s", strings.Join(screen(p), "\n"))
	}
}

func TestUpdatesHasNoWhatsNewTitle(t *testing.T) {
	p := openUpdates(t, []string{"A change"})

	if shows(p, "What's new") {
		t.Fatalf("title still shown:\n%s", strings.Join(screen(p), "\n"))
	}
}

func bullet(t *testing.T) string {
	t.Helper()
	glyph := icons.UI().Bullet

	if glyph == "" {
		t.Fatal("no bullet glyph in icons.json")
	}

	return glyph
}

func TestUpdatesListsEachChangeAsABulletBelowTheVersionInFileOrder(t *testing.T) {
	changes := []string{"First change", "Second change", "Third change"}
	p := openUpdates(t, changes)
	lines := screen(p)
	previous := lineIndex(p, "Version v1.2.2")

	for _, change := range changes {
		at := lineIndex(p, change)

		if at <= previous {
			t.Fatalf("%q out of order:\n%s", change, strings.Join(lines, "\n"))
		}

		if !strings.HasPrefix(strings.TrimSpace(lines[at]), bullet(t)+" "+change) {
			t.Fatalf("%q has no bullet:\n%s", change, strings.Join(lines, "\n"))
		}

		previous = at
	}
}

func TestUpdatesShowsTheVersionOnlyOnce(t *testing.T) {
	p := openUpdates(t, []string{"A change"})
	seen := strings.Count(strings.Join(screen(p), "\n"), "v1.2.2")

	if seen != 1 {
		t.Fatalf("version shown %d times:\n%s", seen, strings.Join(screen(p), "\n"))
	}
}

func textColumn(l string) int { return len(l) - len(strings.TrimLeft(l, " ")) }

func runeColumn(l, text string) int { return len([]rune(l[:strings.Index(l, text)])) }

func TestWrappedChangesHangUnderTheTextNotTheBullet(t *testing.T) {
	longChange := "Wrapped start " + strings.Repeat("word ", PageWidth) + "wrapped end"
	p := openUpdates(t, []string{longChange})
	lines := screen(p)
	first := lines[lineIndex(p, "Wrapped start")]

	if !strings.Contains(first, bullet(t)) {
		t.Fatalf("first line has no bullet:\n%s", strings.Join(lines, "\n"))
	}

	text := runeColumn(first, "Wrapped start")

	for _, continuation := range lines[lineIndex(p, "Wrapped start")+1 : lineIndex(p, "wrapped end")+1] {
		if strings.Contains(continuation, bullet(t)) || textColumn(continuation) != text {
			t.Fatalf("continuation should start at column %d, no bullet:\n%s", text, strings.Join(lines, "\n"))
		}
	}
}

const shortHeight = 12

func screenIn(p *Model, height int) string {
	return ansi.Strip(p.View(panelWidth, height, true))
}

func pressIn(p *Model, height int, k tea.KeyMsg) {
	p.Update(k)
	p.View(panelWidth, height, true)
}

func numbered(prefix string, count int) []string {
	var lines []string

	for i := 1; i <= count; i++ {
		lines = append(lines, prefix+" "+strconv.Itoa(100+i))
	}

	return lines
}

func lastOf(lines []string) string { return lines[len(lines)-1] }

func firstLine(view string) string {
	return strings.TrimSpace(strings.Split(view, "\n")[0])
}

func titled(view, section string) bool { return strings.HasSuffix(firstLine(view), section) }

func scrolledOneLine(before, after string, step int) bool {
	old, now := strings.Split(before, "\n"), strings.Split(after, "\n")
	kept := len(old) - 1

	if step < 0 {
		return slices.Equal(old[:kept], now[1:])
	}

	return slices.Equal(old[1:], now[:kept])
}

func scrollUntil(t *testing.T, p *Model, k tea.KeyMsg, done func(view string) bool) {
	t.Helper()
	step := map[tea.KeyType]int{tea.KeyDown: 1, tea.KeyUp: -1}[k.Type]

	for press := 0; !done(screenIn(p, shortHeight)); press++ {
		if press > len(p.lines) {
			t.Fatalf("scrolling never finished:\n%s", screenIn(p, shortHeight))
		}

		before := screenIn(p, shortHeight)
		pressIn(p, shortHeight, k)

		if after := screenIn(p, shortHeight); !scrolledOneLine(before, after, step) {
			t.Fatalf("each press should scroll one line:\n%s\n----\n%s", before, after)
		}
	}
}

func scrollDownToEnd(t *testing.T, p *Model, end string) {
	t.Helper()
	pressIn(p, shortHeight, key(tea.KeyDown))
	scrollUntil(t, p, key(tea.KeyDown), func(view string) bool { return strings.Contains(view, end) })
}

func TestDownScrollsTheChangelogIntoViewBeforeLeavingUpdates(t *testing.T) {
	changes := numbered("Change", 20)
	p := openUpdates(t, changes)
	p.View(panelWidth, shortHeight, true)
	scrollDownToEnd(t, p, lastOf(changes))
	pressIn(p, shortHeight, key(tea.KeyDown))

	if view := screenIn(p, shortHeight); !titled(view, "Keybindings") {
		t.Fatalf("down at the end of Updates should show the Keybindings title:\n%s", view)
	}
}

func TestUpScrollsBackToTheTopBeforeLeavingUpdates(t *testing.T) {
	changes := numbered("Change", 20)
	p := openUpdates(t, changes)
	p.View(panelWidth, shortHeight, true)
	scrollDownToEnd(t, p, lastOf(changes))
	scrollUntil(t, p, key(tea.KeyUp), func(view string) bool { return titled(view, "Updates") })
	pressIn(p, shortHeight, key(tea.KeyUp))

	if view := screenIn(p, shortHeight); !titled(view, "Layout") {
		t.Fatalf("up at the top of Updates should show Layout:\n%s", view)
	}
}

func TestDownScrollsThePreviewIntoViewBeforeLeavingAppearance(t *testing.T) {
	preview := numbered("Preview line", 20)
	p := open(t)
	p.SetPreview(func(int) string { return strings.Join(preview, "\n") })
	p.View(panelWidth, shortHeight, true)
	scrollDownToEnd(t, p, lastOf(preview))
	pressIn(p, shortHeight, key(tea.KeyDown))

	if view := screenIn(p, shortHeight); !titled(view, "Editor") {
		t.Fatalf("down at the end of Appearance should show the Editor title:\n%s", view)
	}
}

func TestDownOnATallPanelLeavesUpdatesAtOnce(t *testing.T) {
	p := openUpdates(t, []string{"A change"})
	press(p, key(tea.KeyDown), key(tea.KeyDown))

	if view := strings.Join(screen(p), "\n"); !titled(view, "Keybindings") {
		t.Fatalf("with everything shown, down should move straight on:\n%s", view)
	}
}

func TestBlankChangesShowNoBullet(t *testing.T) {
	p := openUpdates(t, []string{"Before", "   ", "", "After"})
	lines := screen(p)
	bullets := strings.Count(strings.Join(lines, "\n"), bullet(t))

	if bullets != 2 || lineIndex(p, "After") != lineIndex(p, "Before")+1 {
		t.Fatalf("blank changes should render nothing, %d bullets:\n%s", bullets, strings.Join(lines, "\n"))
	}
}

func TestWheelScrollSurvivesTheNextRenderWithARowSelected(t *testing.T) {
	p := openKeybindings(t)
	pressIn(p, shortHeight, key(tea.KeyDown))
	selected := selectedLabel(p)

	for range shortHeight {
		if !strings.Contains(screenIn(p, shortHeight), selected) {
			break
		}
		p.Update(tea.MouseMsg{Button: tea.MouseButtonWheelDown, Action: tea.MouseActionPress})
	}

	if strings.Contains(screenIn(p, shortHeight), selected) {
		t.Fatalf("wheel should scroll past %q and stay there:\n%s", selected, screenIn(p, shortHeight))
	}
}

const rowsMovedBeforeShrinking = 8

func TestShrinkingTheHeightKeepsTheSelectedRowInView(t *testing.T) {
	p := openKeybindings(t)

	for range rowsMovedBeforeShrinking {
		pressIn(p, panelHeight, key(tea.KeyDown))
	}

	selected := selectedLabel(p)

	if view := screenIn(p, shortHeight); !strings.Contains(view, selected) {
		t.Fatalf("%q should stay visible after shrinking:\n%s", selected, view)
	}
}

func selectedLabel(p *Model) string {
	return ui.ActionLabel(p.rows()[p.selected].binding.Action)
}

func viewWithoutPanic(t *testing.T, p *Model, width, height int) (view string) {
	t.Helper()
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("View(%d, %d) panicked: %v", width, height, r)
		}
	}()

	return p.View(width, height, true)
}

func TestNonPositiveHeightShowsNothing(t *testing.T) {
	p := open(t)

	for _, height := range []int{0, -1, -5} {
		if view := viewWithoutPanic(t, p, panelWidth, height); view != "" {
			t.Fatalf("height %d should show no lines, got %q", height, view)
		}
	}

	if len(screen(p)) != panelHeight {
		t.Fatalf("page should fill %d rows after growing back, got %d", panelHeight, len(screen(p)))
	}
}
