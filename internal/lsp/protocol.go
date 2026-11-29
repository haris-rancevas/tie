// Package lsp is a minimal Language Server Protocol client: document sync,
// hover, go-to-definition and diagnostics over JSON-RPC on stdio.
package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"strconv"
	"strings"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"` // UTF-16 code units
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

func (l Location) Path() string { return uriToPath(l.URI) }

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"` // 1 error, 2 warning, 3 info, 4 hint
	Message  string `json:"message"`
	Source   string `json:"source"`
}

// Diagnostics is a publishDiagnostics notification: the full set for one file.
type Diagnostics struct {
	Path  string
	Items []Diagnostic
}

// rawMsg is any JSON-RPC message: request, response or notification.
type rawMsg struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string { return fmt.Sprintf("lsp error %d: %s", e.Code, e.Message) }

func pathToURI(p string) string { return (&url.URL{Scheme: "file", Path: p}).String() }

func uriToPath(u string) string {
	if parsed, err := url.Parse(u); err == nil && parsed.Scheme == "file" {
		return parsed.Path
	}
	return u
}

// --- framing: "Content-Length: N\r\n\r\n" + body ---

func writeMessage(w io.Writer, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	length := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		if v, ok := strings.CutPrefix(line, "Content-Length:"); ok {
			if length, err = strconv.Atoi(strings.TrimSpace(v)); err != nil {
				return nil, fmt.Errorf("bad Content-Length %q", v)
			}
		}
	}
	if length < 0 {
		return nil, fmt.Errorf("missing Content-Length")
	}
	body := make([]byte, length)
	_, err := io.ReadFull(r, body)
	return body, err
}

// --- result shapes that vary between servers ---

// hoverText flattens MarkupContent | MarkedString | []MarkedString.
func hoverText(raw json.RawMessage) string {
	var h struct {
		Contents json.RawMessage `json:"contents"`
	}
	if json.Unmarshal(raw, &h) != nil || len(h.Contents) == 0 {
		return ""
	}
	var list []json.RawMessage
	if json.Unmarshal(h.Contents, &list) != nil {
		list = []json.RawMessage{h.Contents}
	}
	var parts []string
	for _, item := range list {
		var s string
		var obj struct{ Value string }
		if json.Unmarshal(item, &s) == nil {
			parts = append(parts, s)
		} else if json.Unmarshal(item, &obj) == nil {
			parts = append(parts, obj.Value)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n\n"))
}

// locations parses Location | []Location | []LocationLink.
func locations(raw json.RawMessage) []Location {
	var items []json.RawMessage
	if json.Unmarshal(raw, &items) != nil {
		items = []json.RawMessage{raw}
	}
	var out []Location
	for _, it := range items {
		var l struct {
			URI                  string `json:"uri"`
			Range                Range  `json:"range"`
			TargetURI            string `json:"targetUri"`
			TargetSelectionRange Range  `json:"targetSelectionRange"`
		}
		if json.Unmarshal(it, &l) != nil {
			continue
		}
		if l.TargetURI != "" {
			out = append(out, Location{l.TargetURI, l.TargetSelectionRange})
		} else if l.URI != "" {
			out = append(out, Location{l.URI, l.Range})
		}
	}
	return out
}
