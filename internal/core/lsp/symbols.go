package lsp

import (
	"encoding/json"
)

type Symbol struct {
	Name     string
	Kind     string
	Position Position
	Span     Range
}

var symbolKinds = map[int]string{
	2: "module", 3: "namespace", 4: "package", 5: "class", 6: "method", 7: "property",
	8: "field", 9: "constructor", 10: "enum", 11: "interface", 12: "function",
	13: "variable", 14: "constant", 22: "enum member", 23: "struct", 26: "type parameter",
}

type documentSymbol struct {
	Name           string           `json:"name"`
	Kind           int              `json:"kind"`
	Range          *Range           `json:"range"`
	SelectionRange *Range           `json:"selectionRange"`
	Location       *Location        `json:"location"`
	Children       []documentSymbol `json:"children"`
}

func (d documentSymbol) position() Position {
	if d.SelectionRange != nil {
		return d.SelectionRange.Start
	}

	if d.Location != nil {
		return d.Location.Range.Start
	}

	return Position{}
}

func (d documentSymbol) span() Range {
	if d.Range != nil {
		return *d.Range
	}

	if d.Location != nil {
		return d.Location.Range
	}

	return Range{}
}

func symbols(raw json.RawMessage) []Symbol {
	var found []documentSymbol
	json.Unmarshal(raw, &found)
	var out []Symbol
	var walk func(items []documentSymbol, parent string)
	walk = func(items []documentSymbol, parent string) {
		for _, d := range items {
			name := d.Name

			if parent != "" {
				name = parent + "." + d.Name
			}

			out = append(out, Symbol{Name: name, Kind: symbolKinds[d.Kind], Position: d.position(), Span: d.span()})
			walk(d.Children, name)
		}
	}

	walk(found, "")

	return out
}
