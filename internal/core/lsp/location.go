package lsp

import (
	"encoding/json"
)

type locationOrLink struct {
	URI                  string `json:"uri"`
	Range                Range  `json:"range"`
	TargetURI            string `json:"targetUri"`
	TargetSelectionRange Range  `json:"targetSelectionRange"`
}

func (l locationOrLink) location() Location {
	if l.TargetURI != "" {
		return Location{l.TargetURI, l.TargetSelectionRange}
	}

	return Location{l.URI, l.Range}
}

func locations(raw json.RawMessage) []Location {
	var out []Location

	for _, item := range oneOrMany(raw) {
		var l locationOrLink
		json.Unmarshal(item, &l)

		if loc := l.location(); loc.URI != "" {
			out = append(out, loc)
		}
	}

	return out
}
