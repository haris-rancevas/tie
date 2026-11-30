package main

import (
	"flag"
	"fmt"
	"html"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/creack/pty"
	"github.com/hinshun/vt10x"
)

func main() {
	cols := flag.Int("cols", 120, "terminal width")
	rows := flag.Int("rows", 30, "terminal height")
	settle := flag.Duration("settle", 2*time.Second, "wait after each step")
	backgrounds := flag.Bool("backgrounds", false, "also report how many cells use each background color")
	svg := flag.String("svg", "", "also write the colored screen to this SVG file")
	flag.Parse()
	if err := run(*cols, *rows, *settle, *backgrounds, *svg, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "ptyshot:", err)
		os.Exit(1)
	}
}

func run(cols, rows int, settle time.Duration, backgrounds bool, svg string, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: ptyshot [flags] <binary> [arg] [-- step...]; steps: move:X,Y click:X,Y key:TEXT")
	}
	command, steps := split(args)
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		return err
	}
	defer cmd.Process.Kill()
	screen := vt10x.New(vt10x.WithSize(cols, rows))
	go io.Copy(io.MultiWriter(&wholeRunes{to: screen}, terminalReplies{tty}), tty)
	time.Sleep(settle)
	for _, step := range steps {
		tty.Write(encode(step))
		time.Sleep(settle)
	}
	fmt.Println(screen.String())
	if backgrounds {
		printBackgrounds(screen, cols, rows)
	}
	if svg != "" {
		return os.WriteFile(svg, []byte(renderSVG(screen, cols, rows)), 0o644)
	}
	return nil
}

func printBackgrounds(screen vt10x.Terminal, cols, rows int) {
	screen.Lock()
	defer screen.Unlock()
	counts := map[vt10x.Color]int{}
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			counts[screen.Cell(x, y).BG]++
		}
	}
	for color, n := range counts {
		fmt.Printf("background %06x: %d cells\n", uint32(color), n)
	}
}

type terminalReplies struct{ tty io.Writer }

var replies = []struct{ query, reply string }{
	{"\x1b]11;?", "\x1b]11;rgb:1e1e/1f1f/2222\x1b\\"},
	{"\x1b[6n", "\x1b[1;1R"},
}

func (r terminalReplies) Write(p []byte) (int, error) {
	for _, q := range replies {
		if strings.Contains(string(p), q.query) {
			r.tty.Write([]byte(q.reply))
		}
	}
	return len(p), nil
}

func split(args []string) (command, steps []string) {
	for i, a := range args {
		if a == "--" {
			return args[:i], args[i+1:]
		}
	}
	return args, nil
}

func encode(step string) []byte {
	kind, value, _ := strings.Cut(step, ":")
	switch kind {
	case "move":
		x, y := coords(value)
		return []byte(fmt.Sprintf("\x1b[<35;%d;%dM", x+1, y+1))
	case "click":
		x, y := coords(value)
		return []byte(fmt.Sprintf("\x1b[<0;%d;%dM\x1b[<0;%d;%dm", x+1, y+1, x+1, y+1))
	default:
		return []byte(value)
	}
}

func coords(value string) (int, int) {
	xs, ys, _ := strings.Cut(value, ",")
	x, _ := strconv.Atoi(xs)
	y, _ := strconv.Atoi(ys)
	return x, y
}

const cellW, cellH = 9, 18

func renderSVG(screen vt10x.Terminal, cols, rows int) string {
	screen.Lock()
	defer screen.Unlock()
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" font-family="Menlo" font-size="14">`, cols*cellW, rows*cellH)
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			g := screen.Cell(x, y)
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, x*cellW, y*cellH, cellW+1, cellH+1, cssColor(g.BG, "#1e1f22"))
			if g.Char != ' ' && g.Char != 0 {
				fmt.Fprintf(&b, `<text x="%d" y="%d" fill="%s">%s</text>`, x*cellW, y*cellH+14, cssColor(g.FG, "#d4d4d4"), html.EscapeString(string(g.Char)))
			}
		}
	}
	return b.String() + "</svg>"
}

func cssColor(c vt10x.Color, fallback string) string {
	switch {
	case c >= vt10x.DefaultFG:
		return fallback
	case c < 256:
		return xterm256(int(c))
	default:
		return fmt.Sprintf("#%06x", uint32(c))
	}
}

var ansi16 = []string{"#000000", "#cd3131", "#0dbc79", "#e5e510", "#2472c8", "#bc3fbc", "#11a8cd", "#e5e5e5",
	"#666666", "#f14c4c", "#23d18b", "#f5f543", "#3b8eea", "#d670d6", "#29b8db", "#ffffff"}

func xterm256(i int) string {
	switch {
	case i < 16:
		return ansi16[i]
	case i < 232:
		level := func(v int) int { return []int{0, 95, 135, 175, 215, 255}[v] }
		i -= 16
		return fmt.Sprintf("#%02x%02x%02x", level(i/36), level(i/6%6), level(i%6))
	default:
		gray := 8 + (i-232)*10
		return fmt.Sprintf("#%02x%02x%02x", gray, gray, gray)
	}
}

type wholeRunes struct {
	to   io.Writer
	rest []byte
}

func (w *wholeRunes) Write(p []byte) (int, error) {
	data := append(w.rest, p...)
	complete := len(data) - incompleteTail(data)
	_, err := w.to.Write(data[:complete])
	w.rest = append([]byte(nil), data[complete:]...)
	return len(p), err
}

func incompleteTail(data []byte) int {
	for back := 1; back <= min(utf8.UTFMax, len(data)); back++ {
		if utf8.RuneStart(data[len(data)-back]) {
			if utf8.FullRune(data[len(data)-back:]) {
				return 0
			}
			return back
		}
	}
	return 0
}
