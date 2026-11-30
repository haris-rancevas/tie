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
