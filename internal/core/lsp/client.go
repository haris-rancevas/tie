package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

const callTimeout = 5 * time.Second

type Client struct {
	Events chan Diagnostics

	wmu sync.Mutex
	w   io.Writer

	mu      sync.Mutex
	next    int
	pending map[int]chan rawMsg

	closeFn    func()
	settings   json.RawMessage
	formatting formatting
}

func NewClient(r io.Reader, w io.Writer) *Client {
	c := &Client{Events: make(chan Diagnostics, 64), w: w, pending: map[int]chan rawMsg{}, closeFn: func() {}}
	go c.readLoop(bufio.NewReader(r))

	return c
}

func Start(root string, argv []string, settings json.RawMessage) (*Client, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Dir = root
	cmd.Stderr = io.Discard
	in, err := cmd.StdinPipe()

	if err != nil {
		return nil, err
	}

	out, err := cmd.StdoutPipe()

	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	c := NewClient(out, in)
	c.closeFn = func() { in.Close(); cmd.Process.Kill(); cmd.Wait() }

	if err := c.initialize(root, settings); err != nil {
		c.closeFn()

		return nil, fmt.Errorf("%s: %w", argv[0], err)
	}

	return c, nil
}

func (c *Client) initialize(root string, settings json.RawMessage) error {
	c.settings = settings
	params := map[string]any{
		"processId": os.Getpid(),
		"rootUri":   pathToURI(root),
		"workspaceFolders": []any{
			map[string]any{"uri": pathToURI(root), "name": "root"},
		},
		"capabilities": map[string]any{
			"textDocument": map[string]any{
				"hover":              map[string]any{"contentFormat": []string{"markdown", "plaintext"}},
				"definition":         map[string]any{"linkSupport": true},
				"documentSymbol":     map[string]any{"hierarchicalDocumentSymbolSupport": true},
				"completion":         map[string]any{"completionItem": map[string]any{"snippetSupport": true}},
				"publishDiagnostics": map[string]any{"tagSupport": map[string]any{"valueSet": []int{TagUnnecessary, TagDeprecated}}},
				"synchronization":    map[string]any{"didSave": true},
				"formatting":         map[string]any{},
				"onTypeFormatting":   map[string]any{},
			},
			"workspace": map[string]any{"configuration": true, "workspaceFolders": true},
		},
	}

	if settings != nil {
		params["initializationOptions"] = settings
	}

	reply, err := c.call("initialize", params)

	if err != nil {
		return err
	}

	c.formatting = readFormatting(reply)

	if err := c.notify("initialized", map[string]any{}); err != nil || settings == nil {
		return err
	}

	return c.notify("workspace/didChangeConfiguration", map[string]any{"settings": settings})
}

func (c *Client) Close() {
	c.call("shutdown", nil)
	c.notify("exit", nil)
	c.closeFn()
}
