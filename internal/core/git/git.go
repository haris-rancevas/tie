package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type FileStatus int

const (
	Unmodified FileStatus = iota
	Modified
	Added
	Untracked
	Deleted
	Renamed
	Conflicted
)

type LineChange int

const (
	Unchanged LineChange = iota
	LineAdded
	LineModified
	LinesDeletedBelow
)

func run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	out, err := cmd.CombinedOutput()

	if err != nil {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(out)))
	}

	return string(out), nil
}

func Statuses(root string) (map[string]FileStatus, error) {
	prefix, err := run(root, "rev-parse", "--show-prefix")

	if err != nil {
		return nil, err
	}

	out, err := run(root, "status", "--porcelain=v1", "-z", "--untracked-files=all")

	if err != nil {
		return nil, err
	}

	return parseStatus(root, strings.TrimSpace(prefix), out), nil
}

func LineChanges(path string) (map[int]LineChange, error) {
	out, err := run(filepath.Dir(path), "diff", "--no-color", "--unified=0", "HEAD", "--", filepath.Base(path))

	return parseHunks(out), err
}

func Diff(path string) (string, error) {
	return run(filepath.Dir(path), "diff", "--no-color", "HEAD", "--", filepath.Base(path))
}
