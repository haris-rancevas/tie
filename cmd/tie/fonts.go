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

var steps = map[icons.Terminal]string{
	icons.ITerm2:        "Fonts installed. In iTerm2: Settings → Profiles → Text: tick \"Use a different font for non-ASCII text\", pick \"Symbols Nerd Font Mono\". Then run tie again.\n",
	icons.AppleTerminal: "Fonts installed. In Terminal.app: Settings → Profiles → Text → Font: pick \"JetBrainsMono Nerd Font Mono\". Then run tie again.\n",
	icons.Unknown:       "Fonts installed. tie doesn't recognise this terminal, so it can't tell you which setting to change. Set a Nerd Font for its text (or its symbols), then run tie again.\n",
}

const alreadyDrawsIcons = "This terminal already draws tie's icons; nothing to install.\n"

func installPinnedFonts() error {
	home, err := os.UserHomeDir()

	if err != nil {
		return err
	}

	dir, err := fontinstall.Dir(runtime.GOOS, home)

	if err != nil {
		return err
	}

	return installFont(os.Stdout, icons.TerminalIn(os.Getenv), fontinstall.Source, dir, fontinstall.Pinned, fontinstall.RefreshCache)
}

func isInstallFont(args []string) bool {
	return len(args) == 2 && args[1] == installFontCommand
}

func installFont(out io.Writer, terminal icons.Terminal, source, dir string, fonts []fontinstall.Font, refreshCache func() error) error {
	if terminal == icons.ShipsIcons {
		_, err := io.WriteString(out, alreadyDrawsIcons)

		return err
	}

	if err := fontinstall.Install(source, dir, fonts); err != nil {
		return err
	}

	refreshErr := refreshCache()

	if refreshErr != nil {
		refreshErr = fmt.Errorf("refresh font cache: %w", refreshErr)
	}

	text, known := steps[terminal]

	if !known {
		text = steps[icons.Unknown]
	}

	_, err := io.WriteString(out, text)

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
