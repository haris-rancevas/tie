package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/creack/pty"
	"github.com/hinshun/vt10x"
)

func main() {
	cols := flag.Int("cols", 120, "terminal width")
	rows := flag.Int("rows", 30, "terminal height")
	settle := flag.Duration("settle", 2*time.Second, "wait after each step")
	backgrounds := flag.Bool("backgrounds", false, "also report how many cells use each background color")
	flag.Parse()
	if err := run(*cols, *rows, *settle, *backgrounds, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "ptyshot:", err)
		os.Exit(1)
	}
}

func run(cols, rows int, settle time.Duration, backgrounds bool, args []string) error {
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
	go io.Copy(io.MultiWriter(screen, terminalReplies{tty}), tty)
	time.Sleep(settle)
	for _, step := range steps {
		tty.Write(encode(step))
		time.Sleep(settle)
	}
	fmt.Println(screen.String())
	if backgrounds {
		printBackgrounds(screen, cols, rows)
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

var replies = map[string]string{
	"\x1b]11;?": "\x1b]11;rgb:1e1e/1f1f/2222\x1b\\",
	"\x1b[6n":   "\x1b[1;1R",
}

func (r terminalReplies) Write(p []byte) (int, error) {
	for query, reply := range replies {
		if strings.Contains(string(p), query) {
			r.tty.Write([]byte(reply))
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
