package listing

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Node struct {
	Path  string
	Depth int
	Dir   bool
}

type Options struct {
	Expanded, Ignored       map[string]bool
	ShowHidden, ShowIgnored bool
}

func (o Options) Read(root string) []Node {
	return o.appendDirectory(nil, root, 0)
}

func (o Options) appendDirectory(nodes []Node, dir string, depth int) []Node {
	entries, err := os.ReadDir(dir)

	if err != nil {
		return nodes
	}

	sort.SliceStable(entries, func(i, j int) bool { return entries[i].IsDir() && !entries[j].IsDir() })

	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())

		if !o.ShowHidden && strings.HasPrefix(entry.Name(), ".") || !o.ShowIgnored && o.Ignored[path] {
			continue
		}

		nodes = append(nodes, Node{Path: path, Depth: depth, Dir: entry.IsDir()})

		if entry.IsDir() && o.Expanded[path] {
			nodes = o.appendDirectory(nodes, path, depth+1)
		}
	}

	return nodes
}
