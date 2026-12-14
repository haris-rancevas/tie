package files

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const roomyLimit = 1 << 20

func written(t *testing.T, content string) string {
	path := filepath.Join(t.TempDir(), "f")
	os.WriteFile(path, []byte(content), 0o644)

	return path
}

func TestReadTextReturnsTheContent(t *testing.T) {
	data, binary, err := ReadText(written(t, "hello"), roomyLimit)

	if err != nil || binary || string(data) != "hello" {
		t.Fatalf("got %q binary %v err %v", data, binary, err)
	}
}

func TestReadTextFlagsANulByteAsBinary(t *testing.T) {
	if _, binary, _ := ReadText(written(t, "a\x00b"), roomyLimit); !binary {
		t.Fatal("a file with a NUL byte should read as binary")
	}
}

func TestReadTextRefusesFilesOverTheLimit(t *testing.T) {
	_, _, err := ReadText(written(t, "too long"), 3)

	if err == nil || !strings.Contains(err.Error(), "too large to open") {
		t.Fatalf("err %v, want too large", err)
	}
}
