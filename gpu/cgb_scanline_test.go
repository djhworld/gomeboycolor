package gpu

import "testing"

func TestCGBBackgroundAndWindowTileRows(t *testing.T) {
	g := NewGPU()
	g.RunningColorGBHardware = true
	g.Write(LCDC, 0xE1) // Signed tile IDs, separate window tile map.
	g.Write(SCROLLX, 253)
	g.Write(SCROLLY, 2)
	g.Write(CGB_VRAM_BANK_SELECT, 0xFF)

	backgroundMap := TILEMAP0 & 0x1FFF
	windowMap := TILEMAP1 & 0x1FFF
	g.vram[0][backgroundMap+31], g.vram[1][backgroundMap+31] = 0x01, 0xE9
	g.vram[0][backgroundMap], g.vram[1][backgroundMap] = 0x80, 0x22
	g.vram[0][backgroundMap+19], g.vram[1][backgroundMap+19] = 0x01, 0x4B
	g.vram[0][windowMap], g.vram[1][windowMap] = 0x01, 0x69
	g.vram[0][windowMap+1], g.vram[1][windowMap+1] = 0x80, 0xA2

	row := [8]byte{1, 2, 3, 0, 1, 3, 2, 0}
	g.tiledata[1][257][5] = row
	g.tiledata[0][128][2] = row
	for palette := range 4 {
		for dot := range 4 {
			g.cgbBackgroundPalettes[palette][dot] = CGBColor(1 + palette*4 + dot)
		}
	}

	checkPixels := func(start, palette int, priority bool, dots string) {
		t.Helper()
		for i := range len(dots) {
			x := start + i
			dot := int(dots[i] - '0')
			if got := g.rawScreenDotData[g.ly][x]; got != dot {
				t.Errorf("x=%d dot=%d, want %d", x, got, dot)
			}
			wantColor := g.cgbBackgroundPalettes[palette][dot].ToRGB()
			if got := g.screenData[g.ly][x]; got != wantColor {
				t.Errorf("x=%d color=%+v, want %+v", x, got, wantColor)
			}
			if got := g.cgbBackgroundPriority[g.ly][x]; got != priority {
				t.Errorf("x=%d priority=%t, want %t", x, got, priority)
			}
		}
	}

	g.RenderBackgroundScanline()
	checkPixels(0, 1, true, "321")       // Fine scroll starts in column 31.
	checkPixels(3, 2, false, "02310321") // The map wraps to column 0.
	checkPixels(155, 3, false, "12301")  // The final tile is clipped.
	if got := g.Read(CGB_VRAM_BANK_SELECT); got != 0xFF {
		t.Errorf("background rendering changed VBK to %#02x", got)
	}

	g.ly = 2 // Use tile row 2 in the window, with WY left at 0.
	g.Write(SCROLLY, 0)
	g.Write(WX, 154)
	g.RenderBackgroundScanline()
	g.Write(CGB_VRAM_BANK_SELECT, 0xFE)
	g.RenderWindowScanline()
	checkPixels(146, 0, false, "0")
	checkPixels(147, 1, false, "10321")
	checkPixels(152, 2, true, "02310321")
	if got := g.Read(CGB_VRAM_BANK_SELECT); got != 0xFE {
		t.Errorf("window rendering changed VBK to %#02x", got)
	}
}
