package framing

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestAdjacentMessagesUseByteLengths(t *testing.T) {
	var wire bytes.Buffer
	for _, value := range []string{"é", "next"} {
		if err := Write(&wire, value); err != nil {
			t.Fatal(err)
		}
	}

	reader := bufio.NewReader(&wire)
	for _, want := range []string{`"é"`, `"next"`} {
		got, err := Read(reader)
		if err != nil || string(got) != want {
			t.Fatalf("got %q, %v, want %q", got, err, want)
		}
	}
}

func TestInterruptedMessageDoesNotDeliverPartialJSON(t *testing.T) {
	reader := bufio.NewReader(strings.NewReader("Content-Length: 9\r\n\r\n{}"))
	if _, err := Read(reader); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("truncated message returned %v", err)
	}
}
