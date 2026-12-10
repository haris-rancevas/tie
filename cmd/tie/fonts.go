package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"tie/internal/core/fontinstall"
	"tie/internal/ui/icons"
)

const installFontCommand = "install-font"

var errNoNerdFont = errors.New("this terminal can't draw tie's icons (Nerd Font missing).\nRun `tie install-font`, then follow the steps it prints.")

const terminalSteps = `Fonts installed. Now pick one in your terminal:
  iTerm2: Settings → Profiles → Text: tick "Use a different font for non-ASCII text", pick "Symbols Nerd Font Mono".
  Terminal.app: Settings → Profiles → Text → Font: pick "JetBrainsMono Nerd Font Mono".
Then run tie again.
`

func installPinnedFonts() error {
	home, err := os.UserHomeDir()

	if err != nil {
		return err
	}

	dir, err := fontinstall.Dir(runtime.GOOS, home)

	if err != nil {
		return err
	}

	return installFont(os.Stdout, fontinstall.Source, dir, fontinstall.Pinned, fontinstall.RefreshCache)
}

func isInstallFont(args []string) bool {
	return len(args) == 2 && args[1] == installFontCommand
}

func installFont(out io.Writer, source, dir string, fonts []fontinstall.Font, refreshCache func() error) error {
	if err := fontinstall.Install(source, dir, fonts); err != nil {
		return err
	}

	refreshErr := refreshCache()

	if refreshErr != nil {
		refreshErr = fmt.Errorf("refresh font cache: %w", refreshErr)
	}

	_, err := io.WriteString(out, terminalSteps)

	return errors.Join(refreshErr, err)
}

func profileFonts(program string) (string, bool) {
	home, _ := os.UserHomeDir()

	if program == "iTerm.app" {
		return iTermFonts(home, iTermBookmarks)
	}

	out, err := exec.Command("plutil", "-convert", "xml1", "-o", "-", filepath.Join(home, "Library", "Preferences", "com.apple.Terminal.plist")).Output()

	return icons.ArchivedText(string(out)), err == nil
}

func iTermBookmarks() ([]byte, error) {
	return exec.Command("defaults", "read", "com.googlecode.iterm2", "New Bookmarks").Output()
}

func iTermFonts(home string, bookmarks func() ([]byte, error)) (string, bool) {
	var fonts strings.Builder
	saved, err := bookmarks()
	read := err == nil
	fonts.Write(saved)
	dynamic := filepath.Join(home, "Library", "Application Support", "iTerm2", "DynamicProfiles")
	entries, _ := os.ReadDir(dynamic)

	for _, entry := range entries {
		profile, _ := os.ReadFile(filepath.Join(dynamic, entry.Name()))
		fonts.Write(profile)
	}

	return fonts.String(), read
}
