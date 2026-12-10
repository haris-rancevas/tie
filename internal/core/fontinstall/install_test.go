package fontinstall

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const (
	symbolsPath  = "NerdFontsSymbolsOnly/SymbolsNerdFontMono-Regular.ttf"
	monoPath     = "JetBrainsMono/Ligatures/JetBrainsMonoNerdFontMono-Regular.ttf"
	symbolsFile  = "SymbolsNerdFontMono-Regular.ttf"
	monoFile     = "JetBrainsMonoNerdFontMono-Regular.ttf"
	symbolsBytes = "symbols font bytes"
	monoBytes    = "mono font bytes"
	wrongSum     = "0000000000000000000000000000000000000000000000000000000000000000"
	home         = "/home/someone"
)

func sum(data string) string {
	digest := sha256.Sum256([]byte(data))

	return hex.EncodeToString(digest[:])
}

func serve(t *testing.T, requests *atomic.Int32) string {
	files := map[string]string{"/" + symbolsPath: symbolsBytes, "/" + monoPath: monoBytes}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		data, ok := files[r.URL.Path]

		if !ok {
			http.NotFound(w, r)

			return
		}

		w.Write([]byte(data))
	}))
	t.Cleanup(server.Close)

	return server.URL + "/"
}

func testFonts() []Font {
	return []Font{{Path: symbolsPath, SHA256: sum(symbolsBytes)}, {Path: monoPath, SHA256: sum(monoBytes)}}
}

func entries(t *testing.T, dir string) []os.DirEntry {
	list, err := os.ReadDir(dir)

	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}

	return list
}

func TestInstallWritesEveryFontIntoTheFontDir(t *testing.T) {
	var requests atomic.Int32
	dir := filepath.Join(t.TempDir(), "fonts")

	if err := Install(serve(t, &requests), dir, testFonts()); err != nil {
		t.Fatal(err)
	}

	symbols, _ := os.ReadFile(filepath.Join(dir, symbolsFile))
	mono, _ := os.ReadFile(filepath.Join(dir, monoFile))

	if string(symbols) != symbolsBytes || string(mono) != monoBytes {
		t.Fatalf("got %q and %q", symbols, mono)
	}
}

func TestInstallSkipsAFontAlreadyThereWithTheSameBytes(t *testing.T) {
	var requests atomic.Int32
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, symbolsFile), []byte(symbolsBytes), 0o644)
	os.WriteFile(filepath.Join(dir, monoFile), []byte(monoBytes), 0o644)

	if err := Install(serve(t, &requests), dir, testFonts()); err != nil {
		t.Fatal(err)
	}

	if got := requests.Load(); got != 0 {
		t.Fatalf("downloaded %d fonts already installed", got)
	}
}

func TestChecksumMismatchWritesNothing(t *testing.T) {
	var requests atomic.Int32
	dir := t.TempDir()
	fonts := testFonts()
	fonts[1].SHA256 = wrongSum

	if err := Install(serve(t, &requests), dir, fonts); err == nil {
		t.Fatal("a font with the wrong checksum should fail")
	}

	if list := entries(t, dir); len(list) != 0 {
		t.Fatalf("wrote %d files", len(list))
	}
}

func TestHTTPErrorWritesNothing(t *testing.T) {
	var requests atomic.Int32
	dir := t.TempDir()
	fonts := append(testFonts(), Font{Path: "missing.ttf", SHA256: wrongSum})

	if err := Install(serve(t, &requests), dir, fonts); err == nil {
		t.Fatal("a missing font should fail")
	}

	if list := entries(t, dir); len(list) != 0 {
		t.Fatalf("wrote %d files", len(list))
	}
}

func TestFontDirIsTheUserFontFolderOfEachSystem(t *testing.T) {
	cases := map[string]string{
		"darwin": filepath.Join(home, "Library", "Fonts"),
		"linux":  filepath.Join(home, ".local", "share", "fonts"),
	}

	for goos, want := range cases {
		got, err := Dir(goos, home)

		if err != nil || got != want {
			t.Errorf("%s: got %q, %v", goos, got, err)
		}
	}

	if _, err := Dir("windows", home); err == nil {
		t.Error("windows has no supported font folder")
	}
}

func TestPinnedFontsAreNerdFonts351(t *testing.T) {
	want := []Font{
		{Path: symbolsPath, SHA256: "fe471e538392f51910faab985fa8e192a39dd3426125edd15b71b3680df0e749"},
		{Path: monoPath, SHA256: "f2a5ea6cfab397445ffab00c0370927b66d61e560a05db5db271b42006381c1a"},
	}

	if Source != "https://github.com/ryanoasis/nerd-fonts/raw/v3.5.1/patched-fonts/" || len(Pinned) != len(want) || Pinned[0] != want[0] || Pinned[1] != want[1] {
		t.Fatalf("got %s %v", Source, Pinned)
	}
}

const stalledTimeout = 50 * time.Millisecond

func TestStalledDownloadFailsWithinTheTimeout(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
	}))
	t.Cleanup(server.Close)
	t.Cleanup(func() { close(release) })
	started := time.Now()

	if err := installWithin(stalledTimeout, server.URL+"/", t.TempDir(), testFonts()); err == nil {
		t.Fatal("a stalled download should fail")
	}

	if waited := time.Since(started); waited > 20*stalledTimeout {
		t.Fatalf("waited %v", waited)
	}
}

func TestFailedRenameLeavesNoPartialFile(t *testing.T) {
	var requests atomic.Int32
	dir := t.TempDir()
	occupied := filepath.Join(dir, symbolsFile)
	os.MkdirAll(filepath.Join(occupied, "inside"), 0o755)

	if err := Install(serve(t, &requests), dir, testFonts()[:1]); err == nil {
		t.Fatal("a folder in the font's place should fail")
	}

	for _, entry := range entries(t, dir) {
		if strings.HasSuffix(entry.Name(), ".partial") {
			t.Fatalf("left %s", entry.Name())
		}
	}
}
