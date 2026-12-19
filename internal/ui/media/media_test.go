package media

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/ansi/kitty"
	"github.com/muesli/termenv"

	"tie/internal/ui/media/internal/cells"
	"tie/internal/ui/media/internal/decode"
	"tie/internal/ui/media/internal/graphics"
	"tie/internal/ui/media/internal/testgif"
	"tie/internal/ui/theme"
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
	cases := map[string]Kind{"a.PNG": Still, "b.gif": Animation, "c.svg": Vector, "p.HEIC": Converted, "d.mp4": Video, "f.MP3": Audio, "e.go": NotMedia}

	for path, want := range cases {
		if KindOf(path) != want {
			t.Errorf("%s: %v, want %v", path, KindOf(path), want)
		}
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

	if err != nil || len(frames) != 2 || frames[0].Delay != 50*time.Millisecond || frames[1].Delay != 100*time.Millisecond {
		t.Fatalf("frames %d err %v", len(frames), err)
	}
}

func openGIF(t *testing.T, k *graphics.Kitty) (*Viewer, tea.Cmd) {
	t.Helper()
	v, load := Open(testgif.Small(t), k, testMaxBytes)
	sendRest, _ := v.Update(load())
	next, _ := v.Update(sendRest())

	return v, next
}

func TestAnimationsAdvanceOnTheirTimerUntilPaused(t *testing.T) {
	v, cmd := openGIF(t, graphics.NewKitty(io.Discard, false))

	if cmd == nil {
		t.Fatal("an animation schedules its next frame")
	}

	if next, handled := v.Update(cmd()); !handled || next == nil || v.current != 1 {
		t.Fatalf("a tick shows the next frame, current %d", v.current)
	}

	other, _ := Open(testgif.Small(t), graphics.NewKitty(io.Discard, false), testMaxBytes)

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

func TestFormatsGoCannotReadAreConvertedByMacOS(t *testing.T) {
	if _, err := exec.LookPath("sips"); err != nil {
		t.Skip("needs macOS sips")
	}
	heic := filepath.Join(t.TempDir(), "photo.heic")

	if out, err := exec.Command("sips", "-s", "format", "heic", writePNG(t, 64, 32), "--out", heic).CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}

	frames, err := Load(heic)

	if err != nil || frames[0].Image.Bounds().Dx() != 64 {
		t.Fatalf("heic decoded %v, %v", frames, err)
	}
}

func TestViewerShowsTheImageAndItsFacts(t *testing.T) {
	v, load := Open(writePNG(t, 64, 32), graphics.NewKitty(io.Discard, false), testMaxBytes)

	if len(v.frames) != 0 || load == nil {
		t.Fatal("images load in the background")
	}

	if next, handled := v.Update(load()); !handled || next != nil {
		t.Fatal("a loaded still image does not tick")
	}

	view := v.View(40, 20)

	if !strings.Contains(view, string(kitty.Placeholder)) || !strings.Contains(v.Facts(), "PNG") || !strings.Contains(v.Facts(), "64 × 32") {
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
	img, err := LoadFirst(testgif.Small(t))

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
	path := testgif.Small(t)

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
	path := testgif.Small(t)
	all, err := Load(path)

	if err != nil {
		t.Fatal(err)
	}

	anim, frames, err := decode.OpenGIF(path, Quality())

	if err != nil || len(frames) != len(all) {
		t.Fatalf("frames %d err %v", len(frames), err)
	}

	for _, i := range []int{0, 1, 0, 1} {
		got, want := anim.Frame(i).(*image.RGBA), all[i].Image.(*image.RGBA)

		if !bytes.Equal(got.Pix, want.Pix) || frames[i].Delay != all[i].Delay {
			t.Fatalf("frame %d differs", i)
		}
	}
}

func TestAClosedViewerStopsTicking(t *testing.T) {
	v, load := Open(testgif.Small(t), graphics.NewKitty(io.Discard, false), testMaxBytes)
	v.Update(load())
	v.Close()

	if cmd, _ := v.Update(tickMsg{v, v.generation}); cmd != nil {
		t.Fatal("a closed viewer must not schedule more frames")
	}
}

func TestHiddenViewersPauseAndResumeWithoutDoubleSpeed(t *testing.T) {
	v, _ := openGIF(t, graphics.NewKitty(io.Discard, false))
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

func TestForgettingAFileDeletesItsImageFromTheTerminal(t *testing.T) {
	path := writePNG(t, 8, 8)
	frames, err := Load(path)

	if err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	k := graphics.NewKitty(&out, false)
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

func TestTerminalsThatAnimatePlayGIFsThemselves(t *testing.T) {
	var out bytes.Buffer
	v, cmd := openGIF(t, graphics.NewKitty(&out, true))

	if cmd != nil {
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
	v, cmd := openGIF(t, graphics.NewKitty(&out, false))

	if cmd == nil {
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
	kittyIn := func(values map[string]string) (*graphics.Kitty, bool) {
		k, ok := detect(env(values), io.Discard).(*graphics.Kitty)

		return k, ok
	}

	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "ghostty", "TERM_PROGRAM_VERSION": "1.4.0"}); !ok || !k.Animates || !k.ShowsMediaFiles() {
		t.Error("Ghostty 1.4 shows media files and plays animations")
	}

	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "ghostty", "TERM_PROGRAM_VERSION": "1.3.2-HEAD-+cb1ef70"}); !ok || k.Animates || !k.ShowsMediaFiles() {
		t.Error("cmux reports an older Ghostty: media files show, and tie plays animations")
	}

	if _, ok := kittyIn(map[string]string{"TERM": "xterm-rex", "REX_BLOCK": "b1"}); !ok || !imageIcons(env(map[string]string{"TERM": "xterm-rex", "REX_BLOCK": "b1"})) {
		t.Error("Rex draws images and image icons")
	}

	if k, ok := kittyIn(map[string]string{"TERM_PROGRAM": "iTerm.app"}); !ok || k.Animates || k.ShowsMediaFiles() {
		t.Error("iTerm2 draws Markdown images but not media files")
	}

	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "ghostty", "TMUX": "1"}), io.Discard).(cells.Blocks); !ok {
		t.Error("inside tmux use half blocks")
	}

	if _, ok := detect(env(map[string]string{"TERM_PROGRAM": "Apple_Terminal"}), io.Discard).(cells.Blocks); !ok {
		t.Error("other terminals use half blocks")
	}
}

func TestMediaFilesShowANoticeWhereTheTerminalCannotDisplayThem(t *testing.T) {
	for name, renderer := range map[string]Renderer{"iTerm2": iTermLike(), "other terminals": cells.Blocks{}} {
		v, load := Open(writePNG(t, 64, 32), renderer, testMaxBytes)

		if load != nil {
			t.Fatalf("%s: nothing is decoded for a file that cannot be shown", name)
		}

		view := ansi.Strip(v.View(60, 20))

		if !strings.Contains(view, notShownHere) || strings.Contains(view, "Ghostty and cmux") {
			t.Fatalf("%s: the notice is missing:\n%s", name, view)
		}

		if !strings.Contains(v.Facts(), "PNG") || !strings.Contains(v.Facts(), "64 × 32") {
			t.Fatalf("%s: the footer facts are missing: %q", name, v.Facts())
		}
	}
}

func iTermLike() Renderer {
	return detect(func(key string) string { return map[string]string{"TERM_PROGRAM": "iTerm.app"}[key] }, io.Discard)
}

func TestMarkdownImagesStillShowInEveryTerminalWithImages(t *testing.T) {
	k := iTermLike().(*graphics.Kitty)

	if lines := k.Lines(image.NewRGBA(image.Rect(0, 0, 4, 4)), 2, 1, 9); !strings.Contains(lines[0], string(kitty.Placeholder)) {
		t.Fatal("iTerm2 still draws still images for Markdown previews")
	}
}

func TestVideosShowANoticeInEveryTerminal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "clip.mp4")

	if err := os.WriteFile(path, []byte("not decoded"), 0o644); err != nil {
		t.Fatal(err)
	}

	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	boldName := lipgloss.NewStyle().Bold(true).Foreground(theme.Muted).Render("tie")
	ghostty := graphics.NewKitty(io.Discard, true)

	for name, renderer := range map[string]Renderer{"Ghostty": ghostty, "iTerm2": iTermLike(), "other terminals": cells.Blocks{}} {
		v, load := Open(path, renderer, testMaxBytes)
		raw := v.View(60, 20)
		view := ansi.Strip(raw)

		if load != nil || !strings.Contains(view, "Video files can't be played in tie.") || !strings.Contains(v.Facts(), "MP4") {
			t.Fatalf("%s: videos show the notice and their facts:\n%s", name, view)
		}

		if strings.Contains(view, "video player") || !strings.Contains(raw, boldName) {
			t.Fatalf("%s: the notice is one line with tie in bold:\n%q", name, raw)
		}
	}
}

func TestMediaFilesOverTheLimitAreTooBigToOpen(t *testing.T) {
	big, small := filepath.Join(t.TempDir(), "big.png"), writePNG(t, 4, 4)

	if err := os.WriteFile(big, make([]byte, testMaxBytes+1), 0o644); err != nil {
		t.Fatal(err)
	}

	ghostty := graphics.NewKitty(io.Discard, true)
	v, load := Open(big, ghostty, testMaxBytes)

	if view := ansi.Strip(v.View(60, 20)); load != nil || !strings.Contains(view, "This file is too big to open in tie.") {
		t.Fatalf("a file over the limit should not load and should say why:\n%s", view)
	}

	if _, load := Open(small, ghostty, testMaxBytes); load == nil {
		t.Fatal("a small image should still load")
	}
}

func TestUnsupportedFilesSayTheirFormatIsNotSupported(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.test")

	if err := os.WriteFile(path, []byte{0x7f, 'E', 'L', 'F', 0}, 0o644); err != nil {
		t.Fatal(err)
	}

	v := Unsupported(path)
	view := ansi.Strip(v.View(60, 20))

	if !strings.Contains(view, "This file's format isn't supported in tie.") || !strings.Contains(v.Facts(), "TEST") {
		t.Fatalf("an unsupported file should say so and show its type:\n%s", view)
	}
}

func TestAGIFShowsOnlyOnceEveryFrameIsInTheTerminal(t *testing.T) {
	var out bytes.Buffer
	v, load := Open(testgif.Small(t), graphics.NewKitty(&out, true), testMaxBytes)
	sendFrames, _ := v.Update(load())

	if strings.Contains(v.View(20, 10), string(kitty.Placeholder)) || sendFrames == nil {
		t.Fatal("no frame shows while the frames go to the terminal in the background")
	}

	v.Update(sendFrames())

	if !strings.Contains(v.View(20, 10), string(kitty.Placeholder)) || !strings.Contains(out.String(), "s=3") {
		t.Fatalf("once every frame is there the GIF shows and the terminal plays it: %q", out.String())
	}
}

func TestClosingAGIFWhileItsFramesAreSentDropsThemFromTheTerminal(t *testing.T) {
	var out bytes.Buffer
	v, load := Open(testgif.Small(t), graphics.NewKitty(&out, true), testMaxBytes)
	sendRest, _ := v.Update(load())
	v.Close()
	v.Update(sendRest())

	if strings.Count(out.String(), "a=d,d=I") < 2 {
		t.Fatalf("both the first frame and the animation are dropped: %q", out.String())
	}
}

const garbagePerFrameBudget = 1 << 20

func TestSendingAGIFMakesLittleGarbagePerFrame(t *testing.T) {
	SetQuality(960)
	v, load := Open(testgif.Screencast(t), graphics.NewKitty(io.Discard, true), testMaxBytes)
	sendRest, _ := v.Update(load())
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	sendRest()
	runtime.ReadMemStats(&after)

	if perFrame := (after.TotalAlloc - before.TotalAlloc) / uint64(len(v.frames)); perFrame > garbagePerFrameBudget {
		t.Fatalf("each frame made %d KB of garbage", perFrame>>10)
	}
}

func showsLoading(v *Viewer) bool {
	return strings.Contains(ansi.Strip(v.View(40, 12)), "Loading")
}

func TestMediaSaysItIsLoadingUntilItIsReady(t *testing.T) {
	v, load := Open(testgif.Small(t), graphics.NewKitty(io.Discard, true), testMaxBytes)

	if !showsLoading(v) {
		t.Fatal("before the file is decoded the tab says it is loading")
	}

	sendRest, _ := v.Update(load())

	if !showsLoading(v) {
		t.Fatal("while the other frames go to the terminal it still says loading")
	}

	v.Update(sendRest())

	if showsLoading(v) {
		t.Fatal("once every frame is there it no longer says loading")
	}
}

const testMaxBytes = 1 << 20

func TestAudioShowsANotice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "song.mp3")

	if err := os.WriteFile(path, []byte("not decoded"), 0o644); err != nil {
		t.Fatal(err)
	}

	v, load := Open(path, cells.Blocks{}, testMaxBytes)

	if view := ansi.Strip(v.View(60, 20)); load != nil || !strings.Contains(view, "Audio files can't be played in tie.") {
		t.Fatalf("audio shows the notice:\n%s", view)
	}
}
