package update

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fakeBrewInstallsNewVersion = `#!/bin/sh
echo "$@" > "$(dirname "$0")/../brew-args"
mkdir -p "$(dirname "$0")/../Cellar/tie/1.1.0/bin"
`

const fakeBrewInstallsNothing = `#!/bin/sh
echo "Warning: tie 1.0.0 already installed"
`

const fakeBrewFails = `#!/bin/sh
echo "Error: No such keg"
exit 1
`

func TestInstallUpgradesAHomebrewInstallWithBrew(t *testing.T) {
	prefix, exe := homebrewInstall(t, fakeBrewInstallsNewVersion)

	if err := Install(nil, Release{Version: "v1.1.0"}, exe); err != nil {
		t.Fatal(err)
	}

	args, _ := os.ReadFile(filepath.Join(prefix, "brew-args"))
	content, _ := os.ReadFile(exe)

	if strings.TrimSpace(string(args)) != "upgrade tie" || string(content) != "old" {
		t.Fatalf("brew ran with %q and the binary is %q", args, content)
	}
}

func TestInstallFailsWhenBrewInstallsNoNewVersion(t *testing.T) {
	for name, script := range map[string]string{"nothing installed": fakeBrewInstallsNothing, "brew fails": fakeBrewFails} {
		t.Run(name, func(t *testing.T) {
			_, exe := homebrewInstall(t, script)

			if err := Install(nil, Release{Version: "v1.1.0"}, exe); err == nil {
				t.Fatal("the update should fail when Homebrew has no tie 1.1.0")
			}
		})
	}
}

func homebrewInstall(t *testing.T, brewScript string) (prefix, exe string) {
	t.Helper()
	prefix = t.TempDir()
	keg := filepath.Join(prefix, "Cellar", "tie", "1.0.0", "bin")
	bin := filepath.Join(prefix, "bin")

	for _, dir := range []string{keg, bin} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.WriteFile(filepath.Join(keg, "tie"), []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(bin, "brew"), []byte(brewScript), 0o755); err != nil {
		t.Fatal(err)
	}

	exe = filepath.Join(bin, "tie")

	if err := os.Symlink(filepath.Join(keg, "tie"), exe); err != nil {
		t.Fatal(err)
	}

	return prefix, exe
}
