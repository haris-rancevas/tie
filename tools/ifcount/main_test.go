package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ifsIn(t *testing.T, src string) int {
	file, err := parser.ParseFile(token.NewFileSet(), "x.go", "package x\n"+src, 0)
	if err != nil {
		t.Fatal(err)
	}
	return countIfs(file)
}

func TestCountsBranchingIfsButNotErrorChecks(t *testing.T) {
	src := `func f(err error, a int) {
	if err != nil { return }
	if a > 1 { if a > 2 {} }
	if a != 0 {}
}`
	if got := ifsIn(t, src); got != 3 {
		t.Fatalf("got %d", got)
	}
}

func TestFindingsReportsOnlyFunctionsOverThreshold(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.go"), []byte(`package a
func busy(a int) { if a > 1 {}; if a > 2 {}; if a > 3 {} }
func calm(a int) { if a > 1 {} }
`), 0o644)
	os.WriteFile(filepath.Join(dir, "a_test.go"), []byte(`package a
func ignored(a int) { if a > 1 {}; if a > 2 {}; if a > 3 {} }
`), 0o644)
	got := findings(dir, 3)
	if len(got) != 1 || !strings.HasSuffix(got[0].name, " busy") || got[0].ifs != 3 {
		t.Fatalf("got %+v", got)
	}
}
