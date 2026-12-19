package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/djhworld/gomeboycolor/types"
)

type kittyDisplay struct {
	tty        *os.File
	id         uint32
	compressed bytes.Buffer
	compressor *zlib.Writer
	encoded    []byte
	packet     []byte
	previous   types.Screen
	columns    int
	rows       int
}

func supportsKittyGraphics(program, term string) bool {
	if strings.HasPrefix(term, "tmux") || strings.HasPrefix(term, "screen") {
		return false
	}
	switch term {
	case "xterm-rex", "xterm-kitty", "xterm-ghostty":
		return true
	}
	return strings.EqualFold(program, "rex") || strings.EqualFold(program, "ghostty")
}

func openKittyDisplay() *kittyDisplay {
	if !supportsKittyGraphics(os.Getenv("TERM_PROGRAM"), os.Getenv("TERM")) {
		return nil
	}
	tty, err := os.OpenFile("/dev/tty", os.O_WRONLY, 0)
	if err != nil {
		return nil
	}
	display := &kittyDisplay{tty: tty, id: rand.Uint32N(^uint32(0)) + 1}
	display.compressor, _ = zlib.NewWriterLevel(&display.compressed, zlib.BestSpeed)
	return display
}

func (d *kittyDisplay) draw(frame *types.Screen, columns, rows int) {
	if d.columns == columns && d.rows == rows && d.previous == *frame {
		return
	}
	d.columns, d.rows, d.previous = columns, rows, *frame
	d.tty.Write(d.encode(&d.previous, columns, rows))
}

func (d *kittyDisplay) encode(frame *types.Screen, columns, rows int) []byte {
	const width, height = inputoutput.SCREEN_WIDTH, inputoutput.SCREEN_HEIGHT
	var pixels [width * height * 3]byte
	offset := 0
	for y := range frame {
		for _, pixel := range frame[y] {
			pixels[offset], pixels[offset+1], pixels[offset+2] = pixel.Red, pixel.Green, pixel.Blue
			offset += 3
		}
	}
	d.compressed.Reset()
	d.compressor.Reset(&d.compressed)
	d.compressor.Write(pixels[:])
	d.compressor.Close()
	d.encoded = base64.StdEncoding.AppendEncode(d.encoded[:0], d.compressed.Bytes())

	// The terminal fits the native bitmap to the pane while preserving its aspect ratio.
	d.packet = fmt.Appendf(d.packet[:0], "\x1b[H\x1b_Ga=T,f=24,o=z,s=%d,v=%d,i=%d,c=%d,r=%d,C=1,q=2,", width, height, d.id, columns, rows)
	for payload := d.encoded; len(payload) > 0; {
		const maxChunk = 4096
		size := min(len(payload), maxChunk)
		if len(payload) > size {
			d.packet = append(d.packet, "m=1;"...)
		} else {
			d.packet = append(d.packet, "m=0;"...)
		}
		d.packet = append(d.packet, payload[:size]...)
		d.packet = append(d.packet, "\x1b\\"...)
		payload = payload[size:]
		if len(payload) > 0 {
			d.packet = append(d.packet, "\x1b_G"...)
		}
	}
	return d.packet
}

func (d *kittyDisplay) close() {
	fmt.Fprintf(d.tty, "\x1b_Ga=d,d=I,i=%d,q=2\x1b\\", d.id)
	d.tty.Close()
}
