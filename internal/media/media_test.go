package media

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
)

func writePNG(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		img.Set(x, 0, color.RGBA{255, 0, 0, 255})
	}
	path := filepath.Join(t.TempDir(), "picture.png")
	file, _ := os.Create(path)
	png.Encode(file, img)
	file.Close()
	return path
}

func TestKindsComeFromTheExtension(t *testing.T) {
	cases := map[string]Kind{"a.PNG": Still, "b.gif": Animation, "c.svg": Vector, "d.mp4": NotMedia, "e.go": NotMedia}
	for path, want := range cases {
		if KindOf(path) != want {
			t.Errorf("%s: %v, want %v", path, KindOf(path), want)
		}
	}
}

func TestFitKeepsTheAspectRatioWithinTheBox(t *testing.T) {
	cols, rows := fit(image.Rect(0, 0, 1600, 800), 40, 40)
	if cols != 40 || rows != 10 {
		t.Fatalf("wide image fit %dx%d", cols, rows)
	}
	cols, rows = fit(image.Rect(0, 0, 400, 1600), 80, 20)
	if rows != 20 || cols != 10 {
		t.Fatalf("tall image fit %dx%d", cols, rows)
	}
	if cols, rows = fit(image.Rect(0, 0, 16, 16), 80, 40); cols != 2 || rows != 1 {
		t.Fatalf("small images are not blown up, got %dx%d", cols, rows)
	}
}

func TestHalfBlocksPaintTwoPixelsPerCell(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	img.Set(0, 1, color.RGBA{0, 0, 255, 255})
	lines := blocks{}.Lines(img, 2, 1, 1)
	if len(lines) != 1 || ansi.StringWidth(lines[0]) != 2 || !strings.Contains(lines[0], "38;2;255;0;0") || !strings.Contains(lines[0], "48;2;0;0;255") {
		t.Fatalf("lines %q", lines)
	}
}

func TestAnimatedGIFsKeepEveryFrameAndItsDelay(t *testing.T) {
	palette := color.Palette{color.Black, color.White}
	animation := &gif.GIF{Delay: []int{5, 0}, Disposal: []byte{0, 0}}
	for range 2 {
		animation.Image = append(animation.Image, image.NewPaletted(image.Rect(0, 0, 4, 4), palette))
	}
	animation.Config = image.Config{Width: 4, Height: 4}
	path := filepath.Join(t.TempDir(), "anim.gif")
	file, _ := os.Create(path)
	gif.EncodeAll(file, animation)
	file.Close()
	frames, err := Load(path)
	if err != nil || len(frames) != 2 || frames[0].Delay != 5*gifDelayUnit || frames[1].Delay != defaultGIFDelay {
		t.Fatalf("frames %d err %v", len(frames), err)
	}
}

func writeGIF(t *testing.T) string {
	t.Helper()
	palette := color.Palette{color.Black, color.White}
	animation := &gif.GIF{Delay: []int{1, 1}, Disposal: []byte{0, 0}, Config: image.Config{Width: 4, Height: 4}}
	for range 2 {
		animation.Image = append(animation.Image, image.NewPaletted(image.Rect(0, 0, 4, 4), palette))
	}
	path := filepath.Join(t.TempDir(), "anim.gif")
	file, _ := os.Create(path)
	gif.EncodeAll(file, animation)
	file.Close()
	return path
}

func TestAnimationsAdvanceOnTheirTimerUntilPaused(t *testing.T) {
	v, load := Open(writeGIF(t), blocks{})
	cmd, _ := v.Update(load())
	if cmd == nil {
		t.Fatal("an animation schedules its next frame")
	}
	if next, handled := v.Update(cmd()); !handled || next == nil || v.current != 1 {
		t.Fatalf("a tick shows the next frame, current %d", v.current)
	}
	other, _ := Open(writeGIF(t), blocks{})
	if _, handled := v.Update(tickMsg{other, other.generation}); handled {
		t.Fatal("ticks for another viewer are ignored")
	}
	v.TogglePlay()
	if next, _ := v.Update(tickMsg{v, v.generation}); next != nil || v.current != 1 {
		t.Fatal("a paused animation stays on its frame")
	}
}

func TestSVGsAreRasterized(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shape.svg")
	os.WriteFile(path, []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 10"><rect width="20" height="10" fill="red"/></svg>`), 0o644)
	frames, err := Load(path)
	if err != nil || frames[0].Image.Bounds().Dx() != Quality() || frames[0].Image.Bounds().Dy() != Quality()/2 {
		t.Fatalf("svg decoded %v, %v", frames, err)
	}
}

func TestViewerShowsTheImageAndItsFacts(t *testing.T) {
	v, load := Open(writePNG(t, 64, 32), blocks{})
	if len(v.frames) != 0 || load == nil {
		t.Fatal("images load in the background")
	}
	if next, handled := v.Update(load()); !handled || next != nil {
		t.Fatal("a loaded still image does not tick")
	}
	view := v.View(40, 20)
	if !strings.Contains(view, upperHalfBlock) || !strings.Contains(ansi.Strip(view), "PNG") || !strings.Contains(ansi.Strip(view), "64 × 32") {
		t.Fatalf("view:\n%s", ansi.Strip(view))
	}
}

func TestRenderFileGivesLinesForImagesOnly(t *testing.T) {
	if lines, ok := RenderFile(writePNG(t, 32, 32), 20, 10); !ok || len(lines) == 0 {
		t.Fatal("images render")
	}
	if _, ok := RenderFile("clip.mp4", 20, 10); ok {
		t.Fatal("videos are not media")
	}
}

func TestLargeImagesAreShrunkAndDecodedOnce(t *testing.T) {
	path := writePNG(t, 2000, 1000)
	frames, err := Load(path)
	if err != nil || frames[0].Image.Bounds().Dx() != Quality() || frames[0].Image.Bounds().Dy() != Quality()/2 {
		t.Fatalf("large images shrink to %d px wide: %v %v", Quality(), frames, err)
	}
	again, _ := Load(path)
	if again[0].Image != frames[0].Image {
		t.Fatal("an unchanged file is decoded only once")
	}
}

func TestMarkdownUsesOnlyTheFirstGIFFrame(t *testing.T) {
	img, err := LoadFirst(writeGIF(t))
	if err != nil || img == nil || img.Bounds().Dx() != 4 {
		t.Fatalf("first frame %v, %v", img, err)
	}
	if _, err := LoadFirst("notes.txt"); err == nil {
		t.Fatal("non-images are refused")
	}
}

func TestQualitySetsHowLargeMediaIsKept(t *testing.T) {
	defer SetQuality(Quality())
	path := writePNG(t, 2000, 1000)
	for _, side := range []int{320, 1280} {
		SetQuality(side)
		frames, err := Load(path)
		if err != nil || frames[0].Image.Bounds().Dx() != side {
			t.Fatalf("quality %d: image is %v wide, err %v", side, frames[0].Image.Bounds().Dx(), err)
		}
		if first, _ := LoadFirst(path); first.Bounds().Dx() != side {
			t.Fatalf("quality %d: first frame is %d wide", side, first.Bounds().Dx())
		}
	}
}

func TestAnimationsAreNotCachedSoClosingFreesThem(t *testing.T) {
	path := writeGIF(t)
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	decoded.Range(func(key, _ any) bool {
		if strings.HasPrefix(key.(string), path+"|") {
			t.Fatalf("animation frames cached under %q", key)
		}
		return true
	})
}

func TestAnimationFramesBuiltOnDemandMatchTheFullDecode(t *testing.T) {
	path := writeGIF(t)
	all, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	anim, frames, err := loadAnimation(path, Quality())
	if err != nil || len(frames) != len(all) {
		t.Fatalf("frames %d err %v", len(frames), err)
	}
	for _, i := range []int{0, 1, 0, 1} {
		got, want := anim.frame(i).(*image.RGBA), all[i].Image.(*image.RGBA)
		if !bytes.Equal(got.Pix, want.Pix) || frames[i].Delay != all[i].Delay {
			t.Fatalf("frame %d differs", i)
		}
	}
}

func TestAClosedViewerStopsTicking(t *testing.T) {
	v, load := Open(writeGIF(t), newKitty(io.Discard, false))
	v.Update(load())
	v.Close()
	if cmd, _ := v.Update(tickMsg{v, v.generation}); cmd != nil {
		t.Fatal("a closed viewer must not schedule more frames")
	}
}

func TestHiddenViewersPauseAndResumeWithoutDoubleSpeed(t *testing.T) {
	v, load := Open(writeGIF(t), newKitty(io.Discard, false))
	v.Update(load())
	inFlight := tickMsg{v, v.generation}
	v.SetVisible(false)
	if cmd, _ := v.Update(inFlight); cmd != nil {
		t.Fatal("a hidden viewer must not schedule more frames")
	}
	if v.SetVisible(true) == nil {
		t.Fatal("showing it again should resume playback")
	}
	if cmd, _ := v.Update(inFlight); cmd != nil {
		t.Fatal("a tick from before the pause must not start a second timer")
	}
}

func sentImages(out *bytes.Buffer) int { return strings.Count(out.String(), "f=100") }

func TestStillImagesGoToTheTerminalOnceAndAreDrawnAsPlaceholders(t *testing.T) {
	var out bytes.Buffer
	k := newKitty(&out, false)
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	lines := k.Lines(img, 3, 2, 0x010203)
	if sentImages(&out) != 1 || strings.Contains(strings.Join(lines, ""), "\x1b_G") {
		t.Fatalf("the image goes to the terminal on its own, not inside the lines: %q", lines)
	}
	if strings.Count(lines[1], string(kitty.Placeholder)) != 3 || !strings.Contains(lines[1], "38;2;1;2;3") || ansi.StringWidth(lines[1]) != 3 {
		t.Fatalf("each row has one placeholder per column in the image id colour: %q", lines[1])
	}
	k.Lines(img, 3, 2, 0x010203)
	k.Lines(img, 30, 20, 0x010203)
	if sentImages(&out) != 1 || !strings.Contains(out.String(), "a=p") {
		t.Fatal("redrawing or resizing places the image again without resending it")
	}
}

func TestForgettingAFileDeletesItsImageFromTheTerminal(t *testing.T) {
	path := writePNG(t, 8, 8)
	frames, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	k := newKitty(&out, false)
	k.Lines(frames[0].Image, 4, 2, 7)
	Forget(path, k)
	if !strings.Contains(out.String(), "a=d,d=I,i=7") {
		t.Fatal("the terminal should drop the image")
	}
	remaining := 0
	decoded.Range(func(key, _ any) bool {
		if strings.HasPrefix(key.(string), path) {
			remaining++
		}
		return true
	})
	if remaining != 0 {
		t.Fatalf("%d decoded entries kept", remaining)
	}
}

func TestQuittingDeletesEveryImageSentToTheTerminal(t *testing.T) {
	var out bytes.Buffer
	k := newKitty(&out, false)
	k.Lines(image.NewRGBA(image.Rect(0, 0, 4, 4)), 2, 1, 5)
	k.Cleanup()
	if !strings.Contains(out.String(), "a=d,d=I,i=5") {
		t.Fatal("quitting should drop the images tie sent")
	}
}

func TestTerminalsThatAnimatePlayGIFsThemselves(t *testing.T) {
	var out bytes.Buffer
	v, load := Open(writeGIF(t), newKitty(&out, true))
	if cmd, _ := v.Update(load()); cmd != nil {
		t.Fatal("tie should not tick frames the terminal plays")
	}
	first := v.View(20, 10)
	if sentImages(&out) != 2 || !strings.Contains(out.String(), "a=f") || !strings.Contains(out.String(), "s=3") {
		t.Fatalf("every frame goes once, then the terminal is told to play: %q", out.String())
	}
	if v.View(20, 10) != first {
		t.Fatal("the screen stays the same while the terminal plays")
	}
	v.TogglePlay()
	if !strings.Contains(out.String(), "s=1") {
		t.Fatal("pausing stops the terminal's playback")
	}
	v.Close()
	if !strings.Contains(out.String(), "a=d,d=I") {
		t.Fatal("closing drops the animation from the terminal")
	}
}

func TestOtherTerminalsGetEachFrameOnceAndTieSwitchesBetweenThem(t *testing.T) {
	var out bytes.Buffer
	v, load := Open(writeGIF(t), newKitty(&out, false))
	if cmd, _ := v.Update(load()); cmd == nil {
		t.Fatal("tie ticks the frames itself")
	}
	if sentImages(&out) != 2 {
		t.Fatalf("each frame goes once, sent %d", sentImages(&out))
	}
	first := v.View(20, 10)
	v.Update(tickMsg{v, v.generation})
	if v.View(20, 10) == first {
		t.Fatal("the next frame is drawn")
	}
	for range 4 {
		v.Update(tickMsg{v, v.generation})
		v.View(20, 10)
	}
	if sentImages(&out) != 2 {
		t.Fatal("looping sends no image again")
	}
}

func TestDetectionMatchesWhatEachSupportedTerminalCanDo(t *testing.T) {
	env := func(values map[string]string) func(string) string { return func(k string) string { return values[k] } }
	kittyIn := func(values map[string]string) (*kittyPlaceholders, bool) {
		k, ok := detect(env(values), io.Discard).(*kittyPlaceholders)
		return k, ok
	}
	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "ghostty", "TERM_PROGRAM_VERSION": "1.4.0"}); !ok || !k.animates {
		t.Error("Ghostty 1.4 shows images and plays animations")
	}
	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "ghostty", "TERM_PROGRAM_VERSION": "1.3.2-HEAD-+cb1ef70"}); !ok || k.animates {
		t.Error("cmux reports an older Ghostty: images, but tie plays animations")
	}
	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "iTerm.app"}); !ok || k.animates {
		t.Error("iTerm2 shows images, but tie plays animations")
	}
	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "ghostty", "TMUX": "1"}), io.Discard).(blocks); !ok {
		t.Error("inside tmux use half blocks")
	}
	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "Apple_Terminal"}), io.Discard).(blocks); !ok {
		t.Error("other terminals use half blocks")
	}
}
