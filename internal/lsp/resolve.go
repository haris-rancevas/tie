package lsp

import (
	"os"
	"os/exec"
	"path/filepath"
)

func Resolve(root, program string) (string, error) {
	local := filepath.Join(root, "node_modules", ".bin", program)
	if info, err := os.Stat(local); err == nil && !info.IsDir() {
		return local, nil
	}
	return exec.LookPath(program)
}
