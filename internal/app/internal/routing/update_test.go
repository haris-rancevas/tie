package routing_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"tie/internal/app/internal/testkit"
	"tie/internal/core/update"
)

func newRelease(t *testing.T) update.AvailableMsg {
	exe := filepath.Join(t.TempDir(), "tie")
	os.WriteFile(exe, []byte("old"), 0o755)
	unreachable := "http://127.0.0.1:1/"

	return update.AvailableMsg{
		Release: update.Release{Version: "v9.9.9", Archive: unreachable + update.ArchiveName("arm64"), Checksums: unreachable + "checksums.txt"},
		Exe:     exe,
	}
}

func TestANewReleaseAsksInADialog(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(newRelease(t))

	if m.Confirm == nil || !strings.Contains(ansi.Strip(m.View()), "tie v9.9.9 is available") {
		t.Fatalf("a new release should open a dialog naming it:\n%s", ansi.Strip(m.View()))
	}
}

func TestNotNowClosesTheUpdateDialog(t *testing.T) {
	m := testkit.OpenA(t)
	release := newRelease(t)
	m.Update(release)
	m.Update(testkit.Key(tea.KeyRunes, 'n'))
	content, _ := os.ReadFile(release.Exe)

	if m.Confirm != nil || string(content) != "old" {
		t.Fatal("not now should close the dialog and leave tie as it is")
	}
}

func TestUpdateThatFailsSaysSo(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(newRelease(t))
	_, cmd := m.Update(testkit.Key(tea.KeyRunes, 'y'))
	testkit.Drive(t, m, cmd, func(msg tea.Msg) bool { _, failed := msg.(update.FailedMsg); return failed })

	if m.Confirm != nil || !strings.Contains(ansi.Strip(m.View()), "Update failed") {
		t.Fatalf("a failed update should close the dialog and say so:\n%s", ansi.Strip(m.View()))
	}
}

func TestInstalledUpdateAsksForARestart(t *testing.T) {
	m := testkit.OpenA(t)
	m.Update(update.InstalledMsg{Version: "v9.9.9"})

	if !strings.Contains(ansi.Strip(m.View()), "Updated to v9.9.9. Restart tie to use it.") {
		t.Fatalf("an installed update should ask for a restart:\n%s", ansi.Strip(m.View()))
	}
}

func TestUpdateWaitsWhileAMenuIsOpen(t *testing.T) {
	m := testkit.OpenA(t)
	m.View()
	testkit.ClickText(t, m, "File")
	m.Update(newRelease(t))

	if m.Confirm != nil {
		t.Fatal("the update dialog should not cover an open menu")
	}

	m.Update(testkit.Key(tea.KeyEsc))

	if m.Confirm == nil {
		t.Fatal("the update dialog should appear once the menu closes")
	}
}

func TestReleasedBuildsCheckForUpdates(t *testing.T) {
	m := testkit.OpenA(t)
	m.SetVersion("v1.0.0")

	if m.CheckForUpdate() == nil {
		t.Fatal("a released build with checks on should look for updates")
	}
}

func TestDevBuildsNeverCheckForUpdates(t *testing.T) {
	m := testkit.OpenA(t)
	m.SetVersion("dev")

	if m.CheckForUpdate() != nil {
		t.Fatal("a build without a release version has nothing to compare")
	}
}

func TestTurningChecksOffStopsThem(t *testing.T) {
	m := testkit.OpenA(t)
	m.SetVersion("v1.0.0")
	m.Cfg.Settings.CheckUpdates = false

	if m.CheckForUpdate() != nil {
		t.Fatal("the setting should turn the check off")
	}
}

func TestSettingsUpdatesShowsTheRunningVersion(t *testing.T) {
	m := testkit.OpenA(t)
	m.SetVersion("v9.8.7")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m.OpenSettings()
	testkit.ClickText(t, m, "Updates")

	if screen := testkit.ScreenText(m); !strings.Contains(screen, "Version v9.8.7") {
		t.Fatalf("settings should show the running version:\n%s", screen)
	}
}
