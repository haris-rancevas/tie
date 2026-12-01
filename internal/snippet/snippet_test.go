package snippet

import (
	"slices"
	"testing"

	"tie/internal/buffer"
)

func TestPlaceholdersBecomeTextAndStopsInOrder(t *testing.T) {
	cases := []struct {
		in    string
		text  string
		stops []Stop
	}{
		{"filter(${1:predicate})", "filter(predicate)", []Stop{{7, 16}, {17, 17}}},
		{"Println(${1:a ...any})$0", "Println(a ...any)", []Stop{{8, 16}, {17, 17}}},
		{"new Promise(${2:executor}, $1)", "new Promise(executor, )", []Stop{{22, 22}, {12, 20}, {23, 23}}},
		{"${1|let,const|} x", "let x", []Stop{{0, 3}, {5, 5}}},
		{`cost \$5 \} done`, "cost $5 } done", nil},
		{"if (${1:a${2:b}}) {\n\t$0\n}", "if (ab) {\n\t\n}", []Stop{{4, 6}, {5, 6}, {11, 11}}},
		{"plain", "plain", nil},
	}
	for _, c := range cases {
		text, stops := Parse(c.in)
		if text != c.text || !slices.Equal(stops, c.stops) {
			t.Errorf("%q: got %q %v, want %q %v", c.in, text, stops, c.text, c.stops)
		}
	}
}

func TestSessionWalksStopsAndFollowsWhatWasTyped(t *testing.T) {
	text, stops := Parse("add(${1:a}, ${2:b})")
	at := buffer.Pos{Row: 3, Col: 4}
	session := NewSession(at, text, stops)
	if first := session.Current(); first != (Range{buffer.Pos{Row: 3, Col: 8}, buffer.Pos{Row: 3, Col: 9}}) {
		t.Fatalf("first stop %v", first)
	}
	typed := buffer.Pos{Row: 3, Col: 8 + len("total")}
	second, more := session.Next(typed)
	if !more || second != (Range{buffer.Pos{Row: 3, Col: 15}, buffer.Pos{Row: 3, Col: 16}}) {
		t.Fatalf("second stop should shift by what was typed: %v", second)
	}
	end, more := session.Next(buffer.Pos{Row: 3, Col: 16})
	if !more || end.Start != (buffer.Pos{Row: 3, Col: 17}) {
		t.Fatalf("final stop after the call: %v", end)
	}
	if _, more := session.Next(end.Start); more {
		t.Fatal("no stops left")
	}
}

func TestStopsOnLaterLinesAreFoundAcrossNewlines(t *testing.T) {
	text, stops := Parse("if (${1:ok}) {\n\t$0\n}")
	session := NewSession(buffer.Pos{Row: 1, Col: 2}, text, stops)
	session.Next(session.Current().End)
	if final := session.Current(); final.Start != (buffer.Pos{Row: 2, Col: 1}) {
		t.Fatalf("final stop %v", final)
	}
}
