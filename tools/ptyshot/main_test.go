package main

import (
	"bytes"
	"testing"
)

func TestWholeRunesHoldsBackASplitCharacter(t *testing.T) {
	var got bytes.Buffer
	w := &wholeRunes{to: &got}
	diagonal := []byte("╱")
	w.Write(append([]byte("ab"), diagonal[:2]...))
	if got.String() != "ab" {
		t.Fatalf("wrote %q before the character was complete", got.String())
	}
	w.Write(diagonal[2:])
	if got.String() != "ab╱" {
		t.Fatalf("got %q", got.String())
	}
}

func TestXterm256Colors(t *testing.T) {
	for index, want := range map[int]string{1: "#cd3131", 63: "#5f5fff", 252: "#d0d0d0"} {
		if got := xterm256(index); got != want {
			t.Errorf("color %d = %s, want %s", index, got, want)
		}
	}
}
