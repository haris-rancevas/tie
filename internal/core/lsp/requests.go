package lsp

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"tie/internal/core/lsp/internal/framing"
)

func (c *Client) send(v any) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()

	return framing.Write(c.w, v)
}

func (c *Client) notify(method string, params any) error {
	return c.send(map[string]any{"jsonrpc": "2.0", "method": method, "params": params})
}

var errServerExited = errors.New("language server exited")

func (c *Client) call(method string, params any) (json.RawMessage, error) {
	id, replies := c.register()
	defer c.unregister(id)

	if err := c.send(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params}); err != nil {
		return nil, err
	}

	return awaitReply(method, replies)
}

func (c *Client) register() (int, chan rawMsg) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next++
	replies := make(chan rawMsg, 1)
	c.pending[c.next] = replies

	return c.next, replies
}

func (c *Client) unregister(id int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.pending, id)
}

func awaitReply(method string, replies chan rawMsg) (json.RawMessage, error) {
	select {
	case reply, open := <-replies:
		if !open {
			return nil, errServerExited
		}

		return reply.Result, reply.err()
	case <-time.After(callTimeout):
		return nil, fmt.Errorf("%s timed out", method)
	}
}
