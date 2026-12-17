package gpu

import (
	"testing"

	"github.com/djhworld/gomeboycolor/constants"
	"github.com/djhworld/gomeboycolor/types"
)

type ignoreIRQ struct{}

func (ignoreIRQ) RequestInterrupt(byte) {}

func TestCGBPaletteIndexWrap(t *testing.T) {
	g := NewGPU()
	g.Write(CGB_BGP_WRITESPEC_REGISTER, 0xBF)
	g.Write(CGB_BGP_WRITEDATA_REGISTER, 0x12)
	g.Write(CGB_BGP_WRITEDATA_REGISTER, 0x34)
	g.Write(CGB_BGP_WRITEDATA_REGISTER, 0x56)

	if got := g.Read(CGB_BGP_WRITESPEC_REGISTER); got != 0x82 {
		t.Fatalf("palette index = %02x, want 82", got)
	}
	if got := g.cgbBackgroundPalettes[0][0]; got != 0x5634 {
		t.Fatalf("first palette colour = %04x, want 5634", got)
	}
	if got := g.cgbBackgroundPalettes[7][3]; got != 0x1200 {
		t.Fatalf("last palette colour = %04x, want 1200", got)
	}
}

func TestLYWrapsDuringLastVBlankLine(t *testing.T) {
	g := NewGPU()
	g.Write(LCDC, 0x80)
	g.ly = 153
	g.clock = 456

	g.Step(2)
	if got := g.Read(LY); got != 153 {
		t.Fatalf("LY two dots into line 153 = %d, want 153", got)
	}
	if stat := g.Read(STAT); stat&0x04 != 0 {
		t.Fatalf("STAT = %02x before LY matches LYC", stat)
	}
	g.Step(2)
	if got := g.Read(LY); got != 0 {
		t.Fatalf("LY four dots into line 153 = %d, want 0", got)
	}
	if mode := g.Read(STAT) & 3; mode != constants.VBLANK_MODE {
		t.Fatalf("mode after LY wrap = %d, want VBlank", mode)
	}
	if stat := g.Read(STAT); stat&0x04 == 0 {
		t.Fatalf("STAT = %02x after LY matches LYC", stat)
	}
}

func TestSTATWritesOnlyChangeInterruptEnables(t *testing.T) {
	g := NewGPU()
	g.Write(LYC, 1)
	g.Write(STAT, 0xFF)
	if got := g.Read(STAT); got != 0xF8 {
		t.Fatalf("STAT = %02x, want F8 with LCD off and LY != LYC", got)
	}

	g.Write(LYC, 0)
	g.Write(STAT, 0)
	if got := g.Read(STAT); got != 0x84 {
		t.Fatalf("STAT = %02x, want 84 with LCD off and LY == LYC", got)
	}
}

func TestScanlineUsesPaletteWrittenDuringOAMSearch(t *testing.T) {
	g := NewGPU()
	g.Step(0)
	g.RunningColorGBHardware = true
	g.Write(LCDC, 0x91)
	for range 114 {
		g.Step(4)
	}

	// This write arrives after the line starts, before its pixels are drawn.
	g.Write(CGB_BGP_WRITEDATA_REGISTER, 0x1F)
	for range 65 {
		g.Step(4)
	}
	if got := g.screenData[1][0]; got != CGBColor(0x1F).ToRGB() {
		t.Fatalf("line 1 first pixel = %+v, want red", got)
	}
}

func TestPublishedFrameStaysStableDuringNextFrame(t *testing.T) {
	g := NewGPU()
	frames := make(chan *types.Screen, 1)
	g.LinkScreen(frames)
	g.LinkIRQHandler(ignoreIRQ{})
	g.Step(0)
	g.Write(LCDC, 0x91)
	g.Write(BGP, 0x03)

	for range 144 * 456 / 4 {
		g.Step(4)
	}
	if len(frames) == 0 {
		t.Fatal("no frame published at VBlank")
	}
	frame := <-frames
	g.Write(BGP, 0x00)
	for range 12 * 456 / 4 {
		g.Step(4)
	}

	if got := g.screenData[0][0]; got != GBColours[0] {
		t.Fatalf("next frame first pixel = %+v, want %+v", got, GBColours[0])
	}
	if got := frame[0][0]; got != GBColours[3] {
		t.Fatalf("published frame first pixel changed to %+v, want %+v", got, GBColours[3])
	}
}
