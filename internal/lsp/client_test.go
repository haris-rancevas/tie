package lsp

import (
	"bufio"
	"encoding/json"
	"io"
	"testing"
)

// fakeServer answers requests with canned results and lets the test push notifications.
type fakeServer struct {
	t       *testing.T
	in      *bufio.Reader
	out     io.Writer
	results map[string]string // method -> raw JSON result
	got     chan rawMsg       // everything the client sent
}

func newPair(t *testing.T, results map[string]string) (*Client, *fakeServer) {
	cr, sw := io.Pipe() // server -> client
	sr, cw := io.Pipe() // client -> server
	s := &fakeServer{t, bufio.NewReader(sr), sw, results, make(chan rawMsg, 32)}
	go s.loop()
	c := NewClient(cr, cw)
	t.Cleanup(func() { cw.Close(); sw.Close() })
	return c, s
}

func (s *fakeServer) loop() {
	for {
		body, err := readMessage(s.in)
		if err != nil {
			return
		}
		var m rawMsg
		json.Unmarshal(body, &m)
		s.got <- m
		if m.ID != nil && m.Method != "" {
			res, ok := s.results[m.Method]
			if !ok {
				res = "null"
			}
			writeMessage(s.out, map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": json.RawMessage(res)})
		}
	}
}

func (s *fakeServer) send(v any) { writeMessage(s.out, v) }

func (s *fakeServer) next(method string) rawMsg {
	for m := range s.got {
		if m.Method == method {
			return m
		}
	}
	s.t.Fatalf("no %s", method)
	return rawMsg{}
}

func TestHoverFormats(t *testing.T) {
	cases := map[string]string{
		`{"contents":{"kind":"markdown","value":"func Foo()"}}`: "func Foo()",
		`{"contents":"plain"}`:                                  "plain",
		`{"contents":["a",{"language":"go","value":"b"}]}`:      "a\n\nb",
		`null`: "",
	}
	for raw, want := range cases {
		c, _ := newPair(t, map[string]string{"textDocument/hover": raw})
		got, err := c.Hover("/x/a.go", Position{1, 2})
		if err != nil || got != want {
			t.Errorf("%s: got %q err %v", raw, got, err)
		}
	}
}

func TestDefinitionFormats(t *testing.T) {
	loc := `{"uri":"file:///x/b.go","range":{"start":{"line":3,"character":4},"end":{"line":3,"character":7}}}`
	link := `{"targetUri":"file:///x/b.go","targetRange":{"start":{"line":0,"character":0},"end":{"line":9,"character":0}},"targetSelectionRange":{"start":{"line":3,"character":4},"end":{"line":3,"character":7}}}`
	for _, raw := range []string{loc, "[" + loc + "]", "[" + link + "]"} {
		c, _ := newPair(t, map[string]string{"textDocument/definition": raw})
		locs, err := c.Definition("/x/a.go", Position{})
		if err != nil || len(locs) != 1 || locs[0].Path() != "/x/b.go" || locs[0].Range.Start != (Position{3, 4}) {
			t.Errorf("%s: %+v %v", raw, locs, err)
		}
	}
}

func TestDiagnosticsAndServerRequests(t *testing.T) {
	c, s := newPair(t, nil)
	// a server->client request must get an answer or servers like gopls stall
	s.send(map[string]any{"jsonrpc": "2.0", "id": 7, "method": "workspace/configuration",
		"params": map[string]any{"items": []any{map[string]any{}, map[string]any{}}}})
	s.send(map[string]any{"jsonrpc": "2.0", "method": "textDocument/publishDiagnostics",
		"params": map[string]any{"uri": "file:///x/a.go", "diagnostics": []any{
			map[string]any{"range": map[string]any{"start": map[string]any{"line": 2, "character": 1}}, "severity": 1, "message": "boom"},
		}}})
	ev := <-c.Events
	if ev.Path != "/x/a.go" || len(ev.Items) != 1 || ev.Items[0].Message != "boom" || ev.Items[0].Range.Start.Line != 2 {
		t.Fatalf("diagnostics %+v", ev)
	}
	reply := <-s.got
	if string(reply.ID) != "7" || string(reply.Result) != "[null,null]" {
		t.Fatalf("config reply id=%s result=%s", reply.ID, reply.Result)
	}
}

func TestDocumentSync(t *testing.T) {
	c, s := newPair(t, nil)
	c.DidOpen("/x/a.go", "go", "package a")
	c.DidChange("/x/a.go", 2, "package b")
	open := s.next("textDocument/didOpen")
	change := s.next("textDocument/didChange")
	var p struct {
		TextDocument struct {
			URI     string
			Version int
		}
		ContentChanges []struct{ Text string }
	}
	json.Unmarshal(change.Params, &p)
	if p.TextDocument.URI != "file:///x/a.go" || p.TextDocument.Version != 2 || p.ContentChanges[0].Text != "package b" {
		t.Fatalf("change %s", change.Params)
	}
	if len(open.Params) == 0 {
		t.Fatal("didOpen without params")
	}
}

func TestForPath(t *testing.T) {
	if s, ok := ForPath("a/main.go"); !ok || s.Lang != "go" || s.Cmd[0] != "gopls" {
		t.Fatalf("go: %+v", s)
	}
	if s, _ := ForPath("x.tsx"); s.Lang != "typescriptreact" || s.ID != "typescript" {
		t.Fatalf("tsx: %+v", s)
	}
	if _, ok := ForPath("notes.txt"); ok {
		t.Fatal("txt has no server")
	}
}
