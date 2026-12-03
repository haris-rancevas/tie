package media

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"os/exec"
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

func TestKittyPlaceholdersSendTheImageOnceAndFillTheBox(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	k := newKitty()
	lines := k.Lines(img, 3, 2, 0x010203)
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "\x1b_G") || strings.Contains(lines[1], "\x1b_G") {
		t.Fatalf("only the first line transmits the image: %q", lines)
	}
	before := k.written.Load()
	k.Lines(img, 30, 20, 0x010203)
	if k.written.Load() != before {
		t.Fatal("resizing reuses the stored image instead of writing it again")
	}
	if strings.Count(lines[1], string(kitty.Placeholder)) != 3 || !strings.Contains(lines[1], "38;2;1;2;3") {
		t.Fatalf("each row has one placeholder per column in the image id color: %q", lines[1])
	}
	if ansi.StringWidth(lines[1]) != 3 {
		t.Fatalf("a placeholder row is %d cells wide", ansi.StringWidth(lines[1]))
	}
}

func TestDetectionPrefersKittyOnlyWhereSupported(t *testing.T) {
	env := func(values map[string]string) func(string) string { return func(k string) string { return values[k] } }
	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "ghostty"})).(*kittyPlaceholders); !ok {
		t.Error("ghostty supports kitty graphics")
	}
	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "ghostty", "TMUX": "1"})).(blocks); !ok {
		t.Error("inside tmux use half blocks")
	}
	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "Apple_Terminal"})).(blocks); !ok {
		t.Error("other terminals use half blocks")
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

func TestForgettingAFileDropsItsDecodedFramesAndImageFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "still.png")
	out, _ := os.Create(path)
	png.Encode(out, image.NewRGBA(image.Rect(0, 0, 8, 8)))
	out.Close()
	frames, err := Load(path)
	if err != nil || len(frames) == 0 {
		t.Fatalf("load: %v", err)
	}
	k := newKitty()
	k.Lines(frames[0].Image, 4, 2, 1)
	file := k.files[frames[0].Image].path
	Forget(path, k)
	remaining := 0
	decoded.Range(func(key, _ any) bool {
		if strings.HasPrefix(key.(string), path) {
			remaining++
		}
		return true
	})
	if _, err := os.Stat(file); remaining != 0 || err == nil || len(k.files) != 0 {
		t.Fatalf("cached entries %d, image file kept %v, stored %d", remaining, err == nil, len(k.files))
	}
}

func TestCleanupRemovesTheImageFilesThisRunWrote(t *testing.T) {
	k := newKitty()
	k.Lines(image.NewRGBA(image.Rect(0, 0, 4, 4)), 2, 1, 1)
	var file string
	for _, stored := range k.files {
		file = stored.path
	}
	k.Cleanup()
	if _, err := os.Stat(file); err == nil {
		t.Fatal("image file should be removed")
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

func TestPlayingAGIFKeepsFilesNotPixelsAndCloseDeletesThem(t *testing.T) {
	k := newKitty()
	v, load := Open(writeGIF(t), k)
	v.Update(load())
	for range 4 {
		v.View(20, 10)
		v.Update(tickMsg{v, v.generation})
	}
	if len(k.files) != 0 || len(k.owned[v.id]) == 0 {
		t.Fatalf("pixels kept for %d images, files %d", len(k.files), len(k.owned[v.id]))
	}
	files := k.owned[v.id]
	v.Close()
	for _, file := range files {
		if _, err := os.Stat(file); err == nil {
			t.Fatalf("%s should be deleted on close", file)
		}
	}
}

func TestAClosedViewerStopsTicking(t *testing.T) {
	v, load := Open(writeGIF(t), newKitty())
	v.Update(load())
	v.Close()
	if cmd, _ := v.Update(tickMsg{v, v.generation}); cmd != nil {
		t.Fatal("a closed viewer must not schedule more frames")
	}
}

func TestHiddenViewersPauseAndResumeWithoutDoubleSpeed(t *testing.T) {
	v, load := Open(writeGIF(t), newKitty())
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

func finishedProcessID(t *testing.T) int {
	t.Helper()
	done := exec.Command("true")
	if err := done.Run(); err != nil {
		t.Fatal(err)
	}
	return done.Process.Pid
}

func TestStartupRemovesImageFilesLeftByRunsThatEnded(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	folder := filepath.Join(os.TempDir(), cacheFolder)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	left := filepath.Join(folder, fmt.Sprintf("%d-1.png", finishedProcessID(t)))
	mine := filepath.Join(folder, fmt.Sprintf("%d-1.png", os.Getpid()))
	running := filepath.Join(folder, fmt.Sprintf("%d-1.png", os.Getppid()))
	for _, path := range []string{left, mine, running} {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	RemoveLeftovers()

	if _, err := os.Stat(left); !os.IsNotExist(err) {
		t.Fatal("a file from a run that ended should be removed")
	}
	for _, kept := range []string{mine, running} {
		if _, err := os.Stat(kept); err != nil {
			t.Fatalf("%s belongs to a running tie and should stay", filepath.Base(kept))
		}
	}
}
