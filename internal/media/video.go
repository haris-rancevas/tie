package media

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os/exec"
	"time"
)

const (
	videoFPS          = 15
	videoFrameDelay   = time.Second / videoFPS
	bytesPerPixel     = 4
	ffmpegCommand     = "ffmpeg"
	videoMaxPixelSide = 960
)

var errNoFFmpeg = errors.New("install ffmpeg to play videos")

type video struct {
	cmd    *exec.Cmd
	stream io.ReadCloser
	w, h   int
}

func startVideo(path string, cols, rows int) (*video, error) {
	if _, err := exec.LookPath(ffmpegCommand); err != nil {
		return nil, errNoFFmpeg
	}
	w, h := videoSize(cols, rows)
	filter := fmt.Sprintf("fps=%d,scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2", videoFPS, w, h, w, h)
	cmd := exec.Command(ffmpegCommand, "-loglevel", "error", "-i", path, "-vf", filter, "-f", "rawvideo", "-pix_fmt", "rgba", "-")
	stream, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return &video{cmd: cmd, stream: stream, w: w, h: h}, nil
}

func videoSize(cols, rows int) (int, int) {
	w, h := cols*cellPixelWidth, rows*cellPixelHeight
	scale := min(1, float64(videoMaxPixelSide)/float64(max(w, h)))
	return even(int(float64(w) * scale)), even(int(float64(h) * scale))
}

func even(n int) int { return max(2, n&^1) }

func (v *video) next() (image.Image, error) {
	frame := image.NewRGBA(image.Rect(0, 0, v.w, v.h))
	_, err := io.ReadFull(v.stream, frame.Pix)
	return frame, err
}

func (v *video) stop() {
	v.stream.Close()
	v.cmd.Process.Kill()
	v.cmd.Wait()
}
