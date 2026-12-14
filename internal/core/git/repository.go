package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var statusNames = [...]string{Unmodified: "", Modified: "modified", Added: "added", Untracked: "untracked", Deleted: "deleted", Renamed: "renamed", Conflicted: "conflicted"}

func (s FileStatus) String() string { return statusNames[s] }

var changeNames = [...]string{Unchanged: "", LineAdded: "added", LineModified: "modified", LinesDeletedBelow: "deleted"}

func (c LineChange) String() string { return changeNames[c] }

func Branch(root string) string {
	out, err := run(root, "rev-parse", "--abbrev-ref", "HEAD")

	if err != nil {
		return ""
	}

	return strings.TrimSpace(out)
}

func AheadBehind(root string) (ahead, behind int) {
	out, err := run(root, "rev-list", "--left-right", "--count", "HEAD...@{upstream}")

	if err != nil {
		return 0, 0
	}

	fmt.Sscan(out, &ahead, &behind)

	return ahead, behind
}

func Ignored(root string) map[string]bool {
	ignored := map[string]bool{}
	out, err := run(root, "ls-files", "--others", "--ignored", "--exclude-standard", "--directory", "-z")

	if err != nil {
		return ignored
	}

	for _, path := range strings.FieldsFunc(out, func(r rune) bool { return r == 0 }) {
		ignored[filepath.Join(root, strings.TrimSuffix(path, "/"))] = true
	}

	return ignored
}

func WatchDirs(root string) []string {
	for dir := root; ; dir = filepath.Dir(dir) {
		gitDir := filepath.Join(dir, ".git")

		if info, err := os.Stat(gitDir); err == nil && info.IsDir() {
			return []string{gitDir, filepath.Join(gitDir, "refs", "heads")}
		}

		if parent := filepath.Dir(dir); parent == dir {
			return nil
		}
	}
}
