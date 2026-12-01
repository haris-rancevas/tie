package lsp

import (
	"cmp"
	"encoding/json"
	"slices"
)

type CompletionItem struct {
	Label, Kind, Detail, Insert string
}

const snippetFormat = 2

var completionKinds = map[int]string{
	2: "method", 3: "function", 4: "constructor", 5: "field", 6: "variable", 7: "class",
	8: "interface", 9: "module", 10: "property", 13: "enum", 14: "keyword", 15: "snippet",
	20: "enum member", 21: "constant", 22: "struct", 25: "type parameter",
}

type completionItem struct {
	Label            string `json:"label"`
	Kind             int    `json:"kind"`
	Detail           string `json:"detail"`
	SortText         string `json:"sortText"`
	InsertText       string `json:"insertText"`
	InsertTextFormat int    `json:"insertTextFormat"`
	TextEdit         *struct {
		NewText string `json:"newText"`
	} `json:"textEdit"`
}

func (c completionItem) insert() string {
	switch {
	case c.InsertTextFormat == snippetFormat:
		return c.Label
	case c.TextEdit != nil && c.TextEdit.NewText != "":
		return c.TextEdit.NewText
	default:
		return cmp.Or(c.InsertText, c.Label)
	}
}

func completions(raw json.RawMessage) []CompletionItem {
	var list struct {
		Items []completionItem `json:"items"`
	}
	if json.Unmarshal(raw, &list) != nil {
		json.Unmarshal(raw, &list.Items)
	}
	slices.SortStableFunc(list.Items, func(a, b completionItem) int {
		return cmp.Compare(cmp.Or(a.SortText, a.Label), cmp.Or(b.SortText, b.Label))
	})
	items := make([]CompletionItem, len(list.Items))
	for i, c := range list.Items {
		items[i] = CompletionItem{Label: c.Label, Kind: completionKinds[c.Kind], Detail: c.Detail, Insert: c.insert()}
	}
	return items
}

func (c *Client) Completion(path string, pos Position) ([]CompletionItem, error) {
	raw, err := c.call("textDocument/completion", map[string]any{"textDocument": doc(path), "position": pos})
	return completions(raw), err
}
