package lsp

func doc(path string) map[string]any { return map[string]any{"uri": pathToURI(path)} }

func (c *Client) DidOpen(path, lang, text string) error {
	return c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{
		"uri": pathToURI(path), "languageId": lang, "version": 1, "text": text,
	}})
}

func (c *Client) DidChange(path string, version int, text string) error {
	return c.notify("textDocument/didChange", map[string]any{
		"textDocument":   map[string]any{"uri": pathToURI(path), "version": version},
		"contentChanges": []any{map[string]any{"text": text}},
	})
}

func (c *Client) DidClose(path string) error {
	return c.notify("textDocument/didClose", map[string]any{"textDocument": doc(path)})
}

func (c *Client) Hover(path string, pos Position) (string, error) {
	raw, err := c.call("textDocument/hover", map[string]any{"textDocument": doc(path), "position": pos})

	return hoverText(raw), err
}

func (c *Client) Symbols(path string) ([]Symbol, error) {
	raw, err := c.call("textDocument/documentSymbol", map[string]any{"textDocument": doc(path)})

	return symbols(raw), err
}

func (c *Client) Definition(path string, pos Position) ([]Location, error) {
	raw, err := c.call("textDocument/definition", map[string]any{"textDocument": doc(path), "position": pos})

	return locations(raw), err
}
