package lsp

import (
	"encoding/json"
	"strings"
)

func oneOrMany(raw json.RawMessage) []json.RawMessage {
	var many []json.RawMessage

	if json.Unmarshal(raw, &many) == nil {
		return many
	}

	return []json.RawMessage{raw}
}

type markedString string

func (m *markedString) UnmarshalJSON(data []byte) error {
	var plain string

	if json.Unmarshal(data, &plain) == nil {
		*m = markedString(plain)

		return nil
	}

	var markup struct{ Value string }
	err := json.Unmarshal(data, &markup)
	*m = markedString(markup.Value)

	return err
}

func hoverText(raw json.RawMessage) string {
	var hover struct{ Contents json.RawMessage }
	json.Unmarshal(raw, &hover)
	var parts []string

	for _, item := range oneOrMany(hover.Contents) {
		var text markedString
		json.Unmarshal(item, &text)
		parts = append(parts, string(text))
	}

	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}
