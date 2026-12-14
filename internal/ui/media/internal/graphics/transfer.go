package graphics

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
)

type commandBuffers struct {
	payload []byte
	command bytes.Buffer
}

func (k *Kitty) send(control string, data []byte) {
	k.sendWith(&commandBuffers{}, control, data)
}

func (k *Kitty) sendWith(buffers *commandBuffers, control string, data []byte) {
	buffers.payload = base64.StdEncoding.AppendEncode(buffers.payload[:0], data)
	buffers.command.Reset()
	payload := buffers.payload

	for first := true; first || len(payload) > 0; first = false {
		chunk := payload[:min(kittyChunk, len(payload))]
		payload = payload[len(chunk):]
		more := 0

		if len(payload) > 0 {
			more = 1
		}

		if first {
			fmt.Fprintf(&buffers.command, "\x1b_G%s,q=2,m=%d;%s\x1b\\", control, more, chunk)
		} else {
			fmt.Fprintf(&buffers.command, "\x1b_Gm=%d;%s\x1b\\", more, chunk)
		}
	}

	k.out.Write(buffers.command.Bytes())
}

var fastPNG = png.Encoder{CompressionLevel: png.BestSpeed}

func encodePNG(img image.Image) []byte {
	var data bytes.Buffer
	fastPNG.Encode(&data, img)

	return data.Bytes()
}

type pngWriter struct {
	encoder png.Encoder
	data    bytes.Buffer
	state   *png.EncoderBuffer
}

func NewPNGWriter() *pngWriter {
	w := &pngWriter{}
	w.encoder = png.Encoder{CompressionLevel: png.BestSpeed, BufferPool: w}

	return w
}

func (w *pngWriter) Get() *png.EncoderBuffer { return w.state }

func (w *pngWriter) Put(b *png.EncoderBuffer) { w.state = b }

func (w *pngWriter) Encode(img image.Image) []byte {
	w.data.Reset()
	w.encoder.Encode(&w.data, img)

	return w.data.Bytes()
}
