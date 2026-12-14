package lsp

import (
	"math"
	"slices"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

func (r Range) EndCharacterOnStartLine() int {
	if r.End.Line == r.Start.Line {
		return r.End.Character
	}

	return math.MaxInt
}

type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

func (l Location) Path() string { return uriToPath(l.URI) }

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"`
	Message  string `json:"message"`
	Source   string `json:"source"`
	Tags     []int  `json:"tags"`
}

const (
	TagUnnecessary = 1
	TagDeprecated  = 2
)

func (d Diagnostic) Unnecessary() bool { return slices.Contains(d.Tags, TagUnnecessary) }

type Diagnostics struct {
	Path  string
	Items []Diagnostic
}
