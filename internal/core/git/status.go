package git

import (
	"path/filepath"
	"strings"
)

var statusRules = []struct {
	matches func(code string) bool
	status  FileStatus
}{
	{func(c string) bool { return c == "??" }, Untracked},
	{func(c string) bool { return strings.Contains(c, "U") || c == "AA" || c == "DD" }, Conflicted},
	{func(c string) bool { return strings.Contains(c, "D") }, Deleted},
	{func(c string) bool { return c[0] == 'R' || c[0] == 'C' }, Renamed},
	{func(c string) bool { return c[0] == 'A' }, Added},
	{func(c string) bool { return true }, Modified},
}

func statusOf(code string) FileStatus {
	for _, rule := range statusRules {
		if rule.matches(code) {
			return rule.status
		}
	}

	return Unmodified
}

func parseStatus(root, rootPrefix, porcelain string) map[string]FileStatus {
	statuses := map[string]FileStatus{}
	entries := strings.FieldsFunc(porcelain, func(r rune) bool { return r == 0 })

	for i := 0; i < len(entries); i++ {
		code, path := entries[i][:2], entries[i][3:]
		relative, _ := filepath.Rel(filepath.FromSlash(rootPrefix), filepath.FromSlash(path))
		statuses[filepath.Join(root, relative)] = statusOf(code)

		if statusOf(code) == Renamed {
			i++
		}
	}

	return statuses
}
