package media

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"tie/internal/icons"
)

const controlsWidth, controlsHeight = 60, 14

func openClip(t *testing.T) *Viewer {
	t.Helper()
	if _, err := exec.LookPath(ffmpegCommand); err != nil {
		t.Skip("ffmpeg not installed")
	}
	path := filepath.Join(t.TempDir(), "clip.mp4")
	if err := exec.Command(ffmpegCommand, "-loglevel", "error", "-f", "lavfi", "-i", "testsrc=size=64x48:rate=10:duration=2", "-pix_fmt", "yuv420p", path).Run(); err != nil {
		t.Skipf("could not make a test clip: %v", err)
	}
	v, cmd := Open(path, blocks{}, controlsWidth, controlsHeight)
	t.Cleanup(v.Close)
	run(v, cmd)
	return v
}

func run(v *Viewer, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, c := range batch {
			run(v, c)
		}
		return
	}
	v.Update(msg)
}

func controlsRow(v *Viewer) string {
	lines := strings.Split(v.View(controlsWidth, controlsHeight), "\n")
	return ansi.Strip(lines[len(lines)-1])
}

func columnOf(line, glyph string, last bool) int {
	col, found := 0, -1
	for _, r := range line {
		if string(r) == glyph && (last || found < 0) {
			found = col
		}
		col += runewidth.RuneWidth(r)
	}
	return found
}

func press(x, y int, action tea.MouseAction) tea.MouseMsg {
	return tea.MouseMsg{X: x, Y: y, Button: tea.MouseButtonLeft, Action: action}
}

func TestVideoControlsShowPlayStateTimeAndProgress(t *testing.T) {
	v := openClip(t)
	row := controlsRow(v)
	if !strings.Contains(row, icons.UI().Pause) || !strings.Contains(row, "0:00") || !strings.Contains(row, "0:02") {
		t.Fatalf("controls %q", row)
	}
	button := columnOf(row, icons.UI().Pause, false)
	v.Mouse(press(button, controlsHeight-1, tea.MouseActionPress))
	if v.playing || !strings.Contains(controlsRow(v), icons.UI().Play) {
		t.Fatal("clicking the button pauses and shows play")
	}
}

func TestDraggingAlongTheBarSeeksWhereItIsLetGo(t *testing.T) {
	v := openClip(t)
	row := controlsRow(v)
	start, end := columnOf(row, icons.UI().Knob, false), columnOf(row, icons.UI().Track, true)
	y := controlsHeight - 1
	v.Mouse(press(start, y, tea.MouseActionPress))
	v.Mouse(tea.MouseMsg{X: (start + end) / 2, Y: y, Action: tea.MouseActionMotion})
	if !strings.Contains(controlsRow(v), "0:01") {
		t.Fatalf("dragging shows the time under the knob: %q", controlsRow(v))
	}
	run(v, v.Mouse(tea.MouseMsg{X: end, Y: y, Action: tea.MouseActionRelease}))
	if v.elapsed < 1900*time.Millisecond {
		t.Fatalf("letting go at the end seeks there, at %v", v.elapsed)
	}
}
