package explorer

import (
	"path/filepath"
	"slices"
	"strings"

	"tie/internal/core/git"
	"tie/internal/feature/editor"
)

const noSeverity editor.Severity = 0

func (m *tree) setIgnored(ignored map[string]bool) {
	m.ignored = ignored
	m.refresh()
}

func (m *tree) setProblems(problems map[string]editor.ProblemCount) {
	m.problems, m.worstInside = map[string]editor.ProblemCount{}, map[string]editor.Severity{}

	for path, count := range problems {
		m.problems[path] = count
		worst := count.Worst()

		for _, at := range slices.Insert(m.foldersAbove(path), 0, path) {
			if seen := m.worstInside[at]; seen == noSeverity || worst < seen {
				m.worstInside[at] = worst
			}
		}
	}
}

func (m *tree) setGitStatuses(statuses map[string]git.FileStatus) {
	m.gitStatuses = map[string]git.FileStatus{}

	for path, status := range statuses {
		m.gitStatuses[path] = status
		m.markParents(path, status)
	}
}

func (m *tree) markParents(path string, status git.FileStatus) {
	for _, dir := range m.foldersAbove(path) {
		m.gitStatuses[dir] = max(m.gitStatuses[dir], status)
	}
}

func (m *tree) foldersAbove(path string) []string {
	var folders []string

	for dir := filepath.Dir(path); strings.HasPrefix(dir, m.root) && dir != m.root; dir = filepath.Dir(dir) {
		folders = append(folders, dir)
	}

	return folders
}
