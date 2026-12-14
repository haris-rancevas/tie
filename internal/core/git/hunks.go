package git

import (
	"regexp"
	"strconv"
)

var hunkHeader = regexp.MustCompile(`(?m)^@@ -\d+(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

func parseHunks(diff string) map[int]LineChange {
	changes := map[int]LineChange{}

	for _, h := range hunkHeader.FindAllStringSubmatch(diff, -1) {
		removed, start, added := count(h[1]), atoi(h[2]), count(h[3])
		markHunk(changes, removed, start, added)
	}

	return changes
}

func markHunk(changes map[int]LineChange, removed, start, added int) {
	switch {
	case added == 0:
		changes[max(start-1, 0)] = LinesDeletedBelow
	case removed == 0:
		markRows(changes, start-1, added, LineAdded)
	default:
		markRows(changes, start-1, added, LineModified)
	}
}

func markRows(changes map[int]LineChange, first, n int, change LineChange) {
	for row := first; row < first+n; row++ {
		changes[row] = change
	}
}

func count(s string) int {
	if s == "" {
		return 1
	}

	return atoi(s)
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)

	return n
}
