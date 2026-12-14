package matching

import (
	"slices"
	"testing"
)

func TestMatchesTouchingIncludeOnesThatRunIntoTheColumns(t *testing.T) {
	line := []rune("abc abc abc")

	if got := slices.Collect(New("ABC").Touching(line, 2, 5)); len(got) != 2 || got[0] != 0 || got[1] != 4 {
		t.Fatalf("matches %v, want the one ending at 2 and the one starting at 4", got)
	}

	if got := slices.Collect(New("abc").Touching(line, 3, 4)); len(got) != 0 {
		t.Fatalf("the space between matches touches none, got %v", got)
	}
}
