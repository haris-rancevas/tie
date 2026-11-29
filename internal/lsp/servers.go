package lsp

import (
	"path/filepath"
	"strings"
)

type Server struct {
	ID   string
	Lang string
	Cmd  []string
}

type serverDef struct {
	id  string
	cmd []string
}

var (
	defs = map[string]serverDef{
		"go":         {"go", []string{"gopls"}},
		"rust":       {"rust", []string{"rust-analyzer"}},
		"typescript": {"typescript", []string{"typescript-language-server", "--stdio"}},
		"python":     {"python", []string{"pyright-langserver", "--stdio"}},
		"c":          {"c", []string{"clangd"}},
		"lua":        {"lua", []string{"lua-language-server"}},
		"zig":        {"zig", []string{"zls"}},
	}

	exts = map[string][2]string{
		".go": {"go", "go"}, ".rs": {"rust", "rust"},
		".ts": {"typescript", "typescript"}, ".tsx": {"typescript", "typescriptreact"},
		".js": {"typescript", "javascript"}, ".jsx": {"typescript", "javascriptreact"},
		".mjs": {"typescript", "javascript"},
		".py":  {"python", "python"},
		".c":   {"c", "c"}, ".h": {"c", "c"}, ".cpp": {"c", "cpp"}, ".cc": {"c", "cpp"}, ".hpp": {"c", "cpp"},
		".lua": {"lua", "lua"}, ".zig": {"zig", "zig"},
	}
)

func ForPath(path string) (Server, bool) {
	e, ok := exts[strings.ToLower(filepath.Ext(path))]
	if !ok {
		return Server{}, false
	}
	d := defs[e[0]]
	return Server{ID: d.id, Lang: e[1], Cmd: d.cmd}, true
}
