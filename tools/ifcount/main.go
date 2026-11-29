package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type finding struct {
	ifs  int
	name string
}

const threshold = 3

func main() {
	results := findings(".", threshold)
	for _, f := range results {
		fmt.Printf("%3d  %s\n", f.ifs, f.name)
	}
	if len(results) > 0 {
		os.Exit(1)
	}
}

func findings(root string, threshold int) []finding {
	var all []finding
	filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err == nil && isProductionGoFile(path) {
			all = append(all, countFile(path, threshold)...)
		}
		return err
	})
	sort.Slice(all, func(i, j int) bool { return all[i].ifs > all[j].ifs })
	return all
}

func isProductionGoFile(path string) bool {
	return strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") && !strings.HasPrefix(path, "tools")
}

func countFile(path string, threshold int) []finding {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return []finding{{0, path + ": " + err.Error()}}
	}
	var out []finding
	for _, fn := range functions(file) {
		if n := countIfs(fn.Body); n >= threshold {
			out = append(out, finding{n, fmt.Sprintf("%s:%d %s", path, fset.Position(fn.Pos()).Line, fn.Name.Name)})
		}
	}
	return out
}

func countIfs(body ast.Node) int {
	n := 0
	ast.Inspect(body, func(node ast.Node) bool {
		if stmt, ok := node.(*ast.IfStmt); ok && !isErrorCheck(stmt.Cond) {
			n++
		}
		return true
	})
	return n
}

func isErrorCheck(cond ast.Expr) bool {
	bin, ok := cond.(*ast.BinaryExpr)
	if !ok || bin.Op != token.NEQ {
		return false
	}
	x, xok := bin.X.(*ast.Ident)
	y, yok := bin.Y.(*ast.Ident)
	return xok && yok && x.Name == "err" && y.Name == "nil"
}

func functions(file *ast.File) []*ast.FuncDecl {
	var fns []*ast.FuncDecl
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			fns = append(fns, fn)
		}
	}
	return fns
}
