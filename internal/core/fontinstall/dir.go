package fontinstall

import (
	"fmt"
	"os/exec"
	"path/filepath"
)

const fontCache = "fc-cache"

func Dir(goos, home string) (string, error) {
	switch goos {
	case "darwin":
		return filepath.Join(home, "Library", "Fonts"), nil
	case "linux":
		return filepath.Join(home, ".local", "share", "fonts"), nil
	}

	return "", fmt.Errorf("installing fonts on %s is not supported", goos)
}

func RefreshCache() error {
	if _, err := exec.LookPath(fontCache); err != nil {
		return nil
	}

	return exec.Command(fontCache, "-f").Run()
}
