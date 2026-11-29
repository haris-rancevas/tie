package lsp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/url"
	"strconv"
	"strings"
)

type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

func (r Range) EndCharacterOnStartLine() int {
	if r.End.Line == r.Start.Line {
		return r.End.Character
	}
	return math.MaxInt
}

type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

func (l Location) Path() string { return uriToPath(l.URI) }

type Diagnostic struct {
	Range    Range  `json:"range"`
	Severity int    `json:"severity"`
	Message  string `json:"message"`
	Source   string `json:"source"`
}

type Diagnostics struct {
	Path  string
	Items []Diagnostic
}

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

func (m rawMsg) err() error {
	if m.Error == nil {
		return nil
	}
	return m.Error
}

func (e *rpcError) Error() string { return fmt.Sprintf("lsp error %d: %s", e.Code, e.Message) }

func pathToURI(p string) string { return (&url.URL{Scheme: "file", Path: p}).String() }

func uriToPath(u string) string {
	if parsed, err := url.Parse(u); err == nil && parsed.Scheme == "file" {
		return parsed.Path
	}
	return u
}

func writeMessage(w io.Writer, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	headers, err := readHeaders(r)
	if err != nil {
		return nil, err
	}
	length, err := strconv.Atoi(headers["Content-Length"])
	if err != nil {
		return nil, fmt.Errorf("bad Content-Length %q", headers["Content-Length"])
	}
	body := make([]byte, length)
	_, err = io.ReadFull(r, body)
	return body, err
}

func readHeaders(r *bufio.Reader) (map[string]string, error) {
	headers := map[string]string{}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		name, value, found := strings.Cut(strings.TrimSpace(line), ":")
		if !found {
			return headers, nil
		}
		headers[name] = strings.TrimSpace(value)
	}
}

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
