package media

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const (
	videoFPS        = 15
	videoFrameDelay = time.Second / videoFPS
	bytesPerPixel   = 4
	ffmpegCommand   = "ffmpeg"
	ffprobeCommand  = "ffprobe"
)

var errNoFFmpeg = errors.New("install ffmpeg to play videos")

type video struct {
	cmd    *exec.Cmd
	stream io.ReadCloser
	w, h   int
	start  time.Duration
	read   int
}

func startVideo(path string, cols, rows int, start time.Duration) (*video, error) {
	if _, err := exec.LookPath(ffmpegCommand); err != nil {
		return nil, errNoFFmpeg
	}
	w, h := videoSize(cols, rows)
	filter := fmt.Sprintf("fps=%d,scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2", videoFPS, w, h, w, h)
	cmd := exec.Command(ffmpegCommand, "-loglevel", "error", "-ss", fmt.Sprintf("%.3f", start.Seconds()), "-i", path, "-vf", filter, "-f", "rawvideo", "-pix_fmt", "rgba", "-")
	stream, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &video{cmd: cmd, stream: stream, w: w, h: h, start: start}, nil
}

func videoDuration(path string) time.Duration {
	out, err := exec.Command(ffprobeCommand, "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", path).Output()
	seconds, parseErr := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil || parseErr != nil {
		return 0
	}
	return time.Duration(seconds * float64(time.Second))
}

func videoSize(cols, rows int) (int, int) {
	w, h := cols*cellPixelWidth, rows*cellPixelHeight
	scale := min(1, float64(Quality())/float64(max(w, h)))
	return even(int(float64(w) * scale)), even(int(float64(h) * scale))
}

func even(n int) int { return max(2, n&^1) }

func (v *video) next() (image.Image, time.Duration, error) {
	frame := image.NewRGBA(image.Rect(0, 0, v.w, v.h))
	_, err := io.ReadFull(v.stream, frame.Pix)
	at := v.start + time.Duration(v.read)*videoFrameDelay
	v.read++
	return frame, at, err
}

func (v *video) stop() {
	v.stream.Close()
	v.cmd.Process.Kill()
	v.cmd.Wait()
}
