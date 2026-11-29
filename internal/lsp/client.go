package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"
)

const callTimeout = 5 * time.Second

// Client talks to one language server. Safe for concurrent use: requests come
// from Bubble Tea commands while a reader goroutine routes replies.
type Client struct {
	Events chan Diagnostics // read by the UI; the reader blocks if nobody listens

	wmu sync.Mutex // one writer at a time on the pipe
	w   io.Writer

	mu      sync.Mutex // guards next and pending
	next    int
	pending map[int]chan rawMsg

	closeFn func()
}

func NewClient(r io.Reader, w io.Writer) *Client {
	c := &Client{Events: make(chan Diagnostics, 64), w: w, pending: map[int]chan rawMsg{}, closeFn: func() {}}
	go c.readLoop(bufio.NewReader(r))
	return c
}

// Start launches argv as a language server rooted at root and initializes it.
func Start(root string, argv []string) (*Client, error) {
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
	if err := c.initialize(root); err != nil {
		c.closeFn()
		return nil, fmt.Errorf("%s: %w", argv[0], err)
	}
	return c, nil
}

func (c *Client) initialize(root string) error {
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
				"publishDiagnostics": map[string]any{},
				"synchronization":    map[string]any{"didSave": true},
			},
			"workspace": map[string]any{"configuration": true, "workspaceFolders": true},
		},
	}
	if err := c.call("initialize", params, nil); err != nil {
		return err
	}
	return c.notify("initialized", map[string]any{})
}

func (c *Client) Close() {
	c.call("shutdown", nil, nil)
	c.notify("exit", nil)
	c.closeFn()
}

func (c *Client) send(v any) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return writeMessage(c.w, v)
}

func (c *Client) notify(method string, params any) error {
	return c.send(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

func (c *Client) call(method string, params any, result *json.RawMessage) error {
	ch := make(chan rawMsg, 1)
	c.mu.Lock()
	c.next++
	id := c.next
	c.pending[id] = ch
	c.mu.Unlock()
	defer func() { c.mu.Lock(); delete(c.pending, id); c.mu.Unlock() }()

	if err := c.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		return err
	}
	select {
	case m, ok := <-ch:
		if !ok {
			return errors.New("language server exited")
		}
		if m.Error != nil {
			return m.Error
		}
		if result != nil {
			*result = m.Result
		}
		return nil
	case <-time.After(callTimeout):
		return fmt.Errorf("%s timed out", method)
	}
}

func (c *Client) readLoop(r *bufio.Reader) {
	defer c.failPending()
	for {
		body, err := readMessage(r)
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

// answerServer replies to server->client requests; unanswered ones can stall a server.
func (c *Client) answerServer(m rawMsg) {
	var result any
	if m.Method == "workspace/configuration" {
		var p struct{ Items []json.RawMessage }
		json.Unmarshal(m.Params, &p)
		result = make([]any, len(p.Items)) // no settings: null for each item
	}
	c.send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": result})
}

// --- document sync & queries ---

func doc(path string) map[string]any { return map[string]any{"uri": pathToURI(path)} }

func (c *Client) DidOpen(path, lang, text string) error {
	return c.notify("textDocument/didOpen", map[string]any{"textDocument": map[string]any{
		"uri": pathToURI(path), "languageId": lang, "version": 1, "text": text,
	}})
}

// DidChange sends the full text (full document sync).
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
	var raw json.RawMessage
	err := c.call("textDocument/hover", map[string]any{"textDocument": doc(path), "position": pos}, &raw)
	return hoverText(raw), err
}

func (c *Client) Definition(path string, pos Position) ([]Location, error) {
	var raw json.RawMessage
	err := c.call("textDocument/definition", map[string]any{"textDocument": doc(path), "position": pos}, &raw)
	return locations(raw), err
}
