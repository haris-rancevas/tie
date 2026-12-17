package media

import "testing"

func TestOnlyKittyGraphicsTerminalsAreSupported(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{"TERM_PROGRAM": "ghostty", "TERM": "xterm-ghostty"}, true},
		{map[string]string{"TERM": "xterm-ghostty", "CMUX_WORKSPACE_ID": "1"}, true},
		{map[string]string{"TERM": "xterm-256color", "REX_SESSION": "work"}, true},
		{map[string]string{"TERM": "xterm-256color", "REX_BLOCK": "b1"}, true},
		{map[string]string{"TERM": "xterm-rex"}, true},
		{map[string]string{"TERM": "xterm-kitty", "KITTY_WINDOW_ID": "1"}, true},
		{map[string]string{"TERM_PROGRAM": "iTerm.app", "TERM": "xterm-256color"}, false},
		{map[string]string{"TERM_PROGRAM": "Apple_Terminal", "TERM": "xterm-256color"}, false},
		{map[string]string{"TERM_PROGRAM": "tmux", "TERM": "tmux-256color", "TMUX": "/tmp/tmux"}, false},
	}

	for _, c := range cases {
		if got := SupportedTerminal(func(key string) string { return c.env[key] }); got != c.want {
			t.Errorf("%v: supported %v, want %v", c.env, got, c.want)
		}
	}
}
