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

func main() {
	threshold := 3
	var findings []finding
	filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasPrefix(path, "tools") {
			return err
		}
		findings = append(findings, countFile(path, threshold)...)
		return nil
	})
	sort.Slice(findings, func(i, j int) bool { return findings[i].ifs > findings[j].ifs })
	for _, f := range findings {
		fmt.Printf("%3d  %s\n", f.ifs, f.name)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}

func countFile(path string, threshold int) []finding {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		panic(err)
	}
	var out []finding
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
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
