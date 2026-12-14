package lsp

import (
	"bufio"
	"encoding/json"
	"strconv"

	"tie/internal/core/lsp/internal/framing"
)

func (c *Client) readLoop(r *bufio.Reader) {
	defer c.failPending()

	for {
		body, err := framing.Read(r)

		if err != nil {
			return
		}

		var m rawMsg

		if json.Unmarshal(body, &m) != nil {
			continue
		}

		switch {
		case m.Method != "" && m.ID != nil:
			c.answerServer(m)
		case m.Method == "textDocument/publishDiagnostics":
			c.publish(m.Params)
		case m.Method == "":
			c.deliver(m)
		}
	}
}

func (c *Client) deliver(m rawMsg) {
	id, err := strconv.Atoi(string(m.ID))

	if err != nil {
		return
	}

	c.mu.Lock()
	ch := c.pending[id]
	c.mu.Unlock()

	if ch != nil {
		ch <- m
	}
}

func (c *Client) failPending() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
}

func (c *Client) publish(params json.RawMessage) {
	var p struct {
		URI         string       `json:"uri"`
		Diagnostics []Diagnostic `json:"diagnostics"`
	}

	if json.Unmarshal(params, &p) == nil {
		c.Events <- Diagnostics{uriToPath(p.URI), p.Diagnostics}
	}
}

func (c *Client) answerServer(m rawMsg) {
	var result any

	if m.Method == "workspace/configuration" {
		var p struct{ Items []json.RawMessage }
		json.Unmarshal(m.Params, &p)
		answers := make([]any, len(p.Items))

		for i := range answers {
			answers[i] = c.settings
		}

		result = answers
	}

	c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": result})
}
