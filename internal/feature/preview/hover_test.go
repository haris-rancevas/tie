package preview

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"tie/config"
	"tie/internal/feature/preview/internal/markdown"
	"tie/internal/ui"
	"tie/internal/ui/icons"
)

func pointAt(x, y int) tea.MouseMsg {
	return tea.MouseMsg{X: slotArea.X + x, Y: slotArea.Y + y, Action: tea.MouseActionMotion, Button: tea.MouseButtonNone}
}

func TestHoveringALinkUnderlinesItUntilThePointerLeaves(t *testing.T) {
	slot, pane := slotShowing(t, "see [other](other.md) here\n")
	before := slot.View()
	x, y := find(t, pane, "other")
	slot.Update(pointAt(x, y))
	hovered := slot.View()

	firstRow := func(view string) string { return ansi.Strip(strings.Split(view, "\n")[0]) }

	if !strings.Contains(hovered, underlineOn) || firstRow(hovered) != firstRow(before) {
		t.Fatalf("hovering should underline the link and keep its text: %q", hovered)
	}

	slot.Update(ui.Away(pointAt(x, y)))

	if strings.Contains(slot.View(), underlineOn) {
		t.Fatal("the underline should go when the pointer leaves the preview")
	}
}

func TestClickingCopyShowsCopiedUntilThePointerMovesOff(t *testing.T) {
	slot, pane := slotShowing(t, "```sh\n"+codeBlock+"\n```\n")
	x, y := find(t, pane, icons.UI().Copy)
	slot.Update(tea.MouseMsg{X: slotArea.X + x, Y: slotArea.Y + y, Action: tea.MouseActionPress, Button: tea.MouseButtonLeft})

	if !strings.Contains(ansi.Strip(slot.View()), icons.UI().Copied) {
		t.Fatal("a copied button should say so")
	}

	slot.Update(pointAt(0, y+2))

	if strings.Contains(ansi.Strip(slot.View()), icons.UI().Copied) {
		t.Fatal("moving off the button should bring back the copy icon")
	}
}

func TestAWrappedLinkUnderlinesOnlyItsOwnRows(t *testing.T) {
	spots := []markdown.Hotspot{{Row: 1, Target: "a"}, {Row: 2, Target: "a"}, {Row: 2, Target: "b"}, {Row: 4, Target: "a"}}
	got := sameLink(spots, spots[0])

	if !slices.Equal(got, spots[:2]) {
		t.Fatalf("got %+v", got)
	}
}

func TestHoveringACopyIconShowsItsUnderlinedImage(t *testing.T) {
	cfg := config.Default()
	defer icons.Configure(cfg.Icons)
	icons.ConfigureWith(cfg.Icons, func(name, _ string, cols int) string {
		return fmt.Sprintf("\x1b[38;2;%d;2;3m", len(name)) + strings.Repeat("\U0010EEEE", cols) + "\x1b[39m"
	})
	slot, pane := slotShowing(t, "```sh\n"+codeBlock+"\n```\n")
	button := pane.doc.Copies[0]
	slot.Update(pointAt(button.From, button.Row))

	if view := slot.View(); !strings.Contains(view, icons.UI().CopyHover) || strings.Contains(view, icons.UI().Copy) {
		t.Fatalf("hovering should swap in the underlined icon: %q", view)
	}
}

func TestHoveringOneOfTwoLinksToTheSamePlaceUnderlinesOnlyIt(t *testing.T) {
	slot, pane := slotShowing(t, "[one](x.md) and [two](x.md)\n")
	x, y := find(t, pane, "one")
	slot.Update(pointAt(x, y))
	view := slot.View()

	if strings.Count(view, underlineOn) == 0 || strings.Contains(view[strings.Index(view, "and"):], underlineOn) {
		t.Fatalf("only the hovered link should be underlined: %q", view)
	}
}

func TestHoveringABadgeFadesItWithoutAnUnderline(t *testing.T) {
	before := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(before) })
	slot, pane := slotShowing(t, `<a href="https://example.com"><img src="https://img.shields.io/badge/a-b-blue" alt="a"></a>`+"\n")
	faded := pane.doc.Faded["https://example.com"][0]
	slot.Update(pointAt(pane.doc.Links[0].From, pane.doc.Links[0].Row))
	view := slot.View()

	if !strings.Contains(view, faded.To) || strings.Contains(view, faded.From) || strings.Contains(view, underlineOn) {
		t.Fatalf("a hovered badge should fade and stay without an underline: %q", view)
	}
}

func TestTheHoveredLinkSaysWhatKindOfPlaceItGoesTo(t *testing.T) {
	slot, pane := slotShowing(t, "[out](https://example.com) [up](#top) [file](doc.md)\n")
	want := map[string]string{"out": icons.DestinationIcon(icons.ExternalPage), "up": icons.DestinationIcon(icons.SamePage), "file": icons.DestinationIcon(icons.File)}

	for word, icon := range want {
		x, y := find(t, pane, word)
		slot.Update(pointAt(x, y))

		if got, target := pane.HoveredLink(slot.current().Path); got != icon || target == "" {
			t.Errorf("%s: icon %q target %q, want %q", word, got, target, icon)
		}
	}

	slot.Update(ui.Away(pointAt(0, 0)))

	if _, target := pane.HoveredLink(""); target != "" {
		t.Fatalf("no link should be hovered after the pointer leaves, got %q", target)
	}
}
