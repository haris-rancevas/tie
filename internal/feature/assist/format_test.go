package assist

import (
	"testing"

	"tie/config"
	"tie/internal/feature/editor"
)

func TestFormattingKeepsTheFilesOwnIndentWidth(t *testing.T) {
	for _, c := range []struct {
		text   string
		spaces int
	}{
		{"a {\n  b {\n    c\n  }\n}\n", 2},
		{"/**\n * doc\n */\na {\n    b\n}\n", 4},
		{"a\nb\n", 4},
	} {
		e := editor.New("a.ts", c.text, config.Default().ResolvedSettings(), nil)

		if got := formatOptions(e, 4); got.TabSize != c.spaces || !got.InsertSpaces {
			t.Errorf("%q formats with %+v, want %d spaces", c.text, got, c.spaces)
		}
	}
}
