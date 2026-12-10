package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"tie/internal/core/fontinstall"
	"tie/internal/ui/icons"
)

const (
	blockedStderr = "tie: this terminal can't draw tie's icons (Nerd Font missing).\nRun `tie install-font`, then follow the steps it prints.\n"
	fontPath      = "Symbols/SymbolsNerdFontMono-Regular.ttf"
	fontBytes     = "font bytes"
)

func TestTerminalWithoutNerdFontStopsBeforeTheAppOpens(t *testing.T) {
	dir := t.TempDir()
	m, err := start(dir, t.TempDir(), false)

	if m != nil {
		m.Close()
		t.Fatal("the app opened")
	}

	if got := fmt.Sprintln("tie:", err); got != blockedStderr {
		t.Fatalf("got %q", got)
	}
}

func TestInstallFontInstallsThenPrintsTheTerminalSteps(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(fontBytes))
	}))
	t.Cleanup(server.Close)
	digest := sha256.Sum256([]byte(fontBytes))
	fonts := []fontinstall.Font{{Path: fontPath, SHA256: hex.EncodeToString(digest[:])}}
	dir := t.TempDir()
	var out strings.Builder

	if err := installFont(&out, server.URL+"/", dir, fonts, refreshedCache); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(dir, filepath.Base(fontPath))); err != nil {
		t.Fatal(err)
	}

	for _, step := range []string{"iTerm2", "Use a different font for non-ASCII text", "Symbols Nerd Font Mono", "Terminal.app", "JetBrainsMono Nerd Font Mono", "run tie again"} {
		if !strings.Contains(out.String(), step) {
			t.Errorf("steps miss %q:\n%s", step, out.String())
		}
	}
}

func TestInstallFontFailureShowsNoSteps(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(server.Close)
	fonts := []fontinstall.Font{{Path: fontPath, SHA256: fontPath}}
	var out strings.Builder

	if err := installFont(&out, server.URL+"/", t.TempDir(), fonts, refreshedCache); err == nil || out.Len() != 0 {
		t.Fatalf("err %v, printed %q", err, out.String())
	}
}

const (
	dynamicProfile = `{"Profiles": [{"Name": "Work", "Non Ascii Font": "SymbolsNerdFontMono-Regular 12"}]}`
	monacoDynamic  = `{"Profiles": [{"Name": "Work", "Normal Font": "Monaco 12"}]}`
	monacoBookmark = `"Normal Font" = "Monaco 12";`
)

var errFontCache = errors.New("fc-cache failed")

func unreadableBookmarks() ([]byte, error) { return nil, errors.New("no iTerm2 prefs") }

func monacoBookmarks() ([]byte, error) { return []byte(monacoBookmark), nil }

func refreshedCache() error { return nil }

func failingCache() error { return errFontCache }

func withDynamicProfile(t *testing.T, profile string) string {
	home := t.TempDir()
	profiles := filepath.Join(home, "Library", "Application Support", "iTerm2", "DynamicProfiles")
	os.MkdirAll(profiles, 0o755)
	os.WriteFile(filepath.Join(profiles, "work.json"), []byte(profile), 0o644)

	return home
}

func realITermEnv(name string) string {
	return map[string]string{"TERM_PROGRAM": "iTerm.app", "ITERM_SESSION_ID": "w0t0p0:1", "TERM": "xterm-256color"}[name]
}

func TestITermFontsAddDynamicProfilesToTheBookmarks(t *testing.T) {
	fonts, read := iTermFonts(withDynamicProfile(t, dynamicProfile), monacoBookmarks)

	if !read || !strings.Contains(fonts, monacoBookmark) || !strings.Contains(fonts, "SymbolsNerdFontMono-Regular") {
		t.Fatalf("read %v, fonts %q", read, fonts)
	}
}

func TestUnreadableITermBookmarksStartTieWhateverTheDynamicProfiles(t *testing.T) {
	home := withDynamicProfile(t, monacoDynamic)
	fonts := func(string) (string, bool) { return iTermFonts(home, unreadableBookmarks) }

	if !icons.HasNerdFont(realITermEnv, fonts) {
		t.Fatal("unreadable bookmarks should start tie")
	}
}

func TestITermFontsWithoutDynamicProfilesAreTheBookmarks(t *testing.T) {
	bookmarks := func() ([]byte, error) { return []byte(dynamicProfile), nil }
	fonts, read := iTermFonts(t.TempDir(), bookmarks)

	if !read || fonts != dynamicProfile {
		t.Fatalf("read %v, fonts %q", read, fonts)
	}

	if _, read := iTermFonts(t.TempDir(), unreadableBookmarks); read {
		t.Fatal("nothing was read")
	}
}

func TestInstallFontRunsOnlyAsTheSoleArgument(t *testing.T) {
	cases := map[string]bool{"tie install-font": true, "tie install-font extra": false, "tie": false, "tie install-font.go": false}

	for line, want := range cases {
		if got := isInstallFont(strings.Fields(line)); got != want {
			t.Errorf("%s: got %v", line, got)
		}
	}
}

func TestFontCacheFailureStillPrintsTheSteps(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(fontBytes))
	}))
	t.Cleanup(server.Close)
	digest := sha256.Sum256([]byte(fontBytes))
	fonts := []fontinstall.Font{{Path: fontPath, SHA256: hex.EncodeToString(digest[:])}}
	var out strings.Builder
	err := installFont(&out, server.URL+"/", t.TempDir(), fonts, failingCache)

	if !errors.Is(err, errFontCache) || !strings.Contains(err.Error(), "refresh font cache: ") {
		t.Fatalf("got %v", err)
	}

	if !strings.Contains(out.String(), "run tie again") {
		t.Fatalf("no steps printed: %q", out.String())
	}
}
