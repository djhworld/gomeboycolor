package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"io"
	"math/rand/v2"
	"testing"

	"github.com/djhworld/gomeboycolor/types"
)

func TestSupportsKittyGraphics(t *testing.T) {
	for _, tc := range []struct {
		program string
		term    string
		want    bool
	}{
		{term: "xterm-ghostty", want: true},
		{program: "ghostty", term: "xterm-256color", want: true},
		{program: "ghostty", term: "tmux-256color", want: false},
		{term: "xterm-kitty", want: true},
		{term: "xterm-rex", want: true},
		{program: "rex", term: "xterm-256color", want: true},
		{term: "xterm-256color", want: false},
	} {
		if got := supportsKittyGraphics(tc.program, tc.term); got != tc.want {
			t.Errorf("TERM_PROGRAM=%q TERM=%q: got %t, want %t", tc.program, tc.term, got, tc.want)
		}
	}
}

func TestKittyDisplaySendsNativeFrame(t *testing.T) {
	display := kittyDisplay{id: 1}
	display.compressor, _ = zlib.NewWriterLevel(&display.compressed, zlib.BestSpeed)

	var frame types.Screen
	var expected []byte
	random := rand.New(rand.NewPCG(1, 2))
	for y := range frame {
		for x := range frame[y] {
			pixel := types.RGB{Red: byte(random.Uint32()), Green: byte(random.Uint32()), Blue: byte(random.Uint32())}
			frame[y][x] = pixel
			expected = append(expected, pixel.Red, pixel.Green, pixel.Blue)
		}
	}

	packet := display.encode(&frame, 80, 24)
	if !bytes.HasPrefix(packet, []byte("\x1b[H\x1b_Ga=T,f=24,o=z,s=160,v=144,i=1,c=80,r=24,C=1,q=2,m=1;")) {
		t.Fatal("expected a native-size frame fitted to the 80×24 pane")
	}

	var payload []byte
	chunks := bytes.Split(packet, []byte("\x1b\\"))
	for _, chunk := range chunks[:len(chunks)-1] {
		_, data, ok := bytes.Cut(chunk, []byte(";"))
		if !ok || len(data) > 4096 {
			t.Fatalf("invalid Kitty graphics chunk with %d payload bytes", len(data))
		}
		payload = append(payload, data...)
	}

	decoded := base64.NewDecoder(base64.StdEncoding, bytes.NewReader(payload))
	reader, err := zlib.NewReader(decoded)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	pixels, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(pixels, expected) {
		t.Fatal("decoded terminal image differs from the original framebuffer")
	}
}
