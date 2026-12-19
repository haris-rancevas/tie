package update

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	cellarDir   = string(filepath.Separator) + "Cellar" + string(filepath.Separator)
	formulaName = "tie"
)

func homebrewPrefix(binary string) (string, bool) {
	before, _, found := strings.Cut(binary, cellarDir)

	return before, found
}

func brewUpgrade(prefix string, r Release) error {
	brew := filepath.Join(prefix, "bin", "brew")

	if out, err := exec.Command(brew, "update", "--quiet").CombinedOutput(); err != nil {
		return fmt.Errorf("brew update: %s", lastLine(out))
	}

	out, err := exec.Command(brew, "upgrade", formulaName).CombinedOutput()

	if err != nil {
		return fmt.Errorf("brew upgrade %s: %s", formulaName, lastLine(out))
	}

	keg := filepath.Join(prefix, "Cellar", formulaName, strings.TrimPrefix(r.Version, "v"))

	if _, err := os.Stat(keg); err != nil {
		return fmt.Errorf("Homebrew has no %s %s yet: %s", formulaName, r.Version, lastLine(out))
	}

	return nil
}

func lastLine(out []byte) string {
	lines := bytes.Split(bytes.TrimSpace(out), []byte("\n"))

	return string(lines[len(lines)-1])
}
