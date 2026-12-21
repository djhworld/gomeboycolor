package gpu

import (
	"testing"

	"github.com/djhworld/gomeboycolor/types"
)

func TestSprite8x8PushPop(t *testing.T) {
	sprite := NewSprite8x8()

	if sprite.IsScanlineDrawQueueEmpty() != true {
		t.Log("Expected draw queue to be empty")
		t.Fail()
	}

	sprite.PushScanlines(1, 8)

	if sprite.IsScanlineDrawQueueEmpty() != false {
		t.Log("Expected draw queue to be full of values")
		t.Fail()
	}

	for i := 0; i < 8; i++ {
		j, k := sprite.PopScanline()

		if j != i+1 {
			t.Log("Expected j =", i+1)
			t.Fail()
		}

		if k != i {
			t.Log("Expected k =", i)
			t.Fail()
		}
	}

	if sprite.IsScanlineDrawQueueEmpty() != true {
		t.Log("Expected draw queue to be empty")
		t.Fail()
	}
}

func TestSprite8x16PushPop(t *testing.T) {
	sprite := NewSprite8x16()

	if sprite.IsScanlineDrawQueueEmpty() != true {
		t.Log("Expected draw queue to be empty")
		t.Fail()
	}

	sprite.PushScanlines(1, 16)

	if sprite.IsScanlineDrawQueueEmpty() != false {
		t.Log("Expected draw queue to be full of values")
		t.Fail()
	}

	for i := 0; i < 16; i++ {
		j, k := sprite.PopScanline()

		if j != i+1 {
			t.Log("Expected j =", i+1)
			t.Fail()
		}

		if k != i {
			t.Log("Expected k =", i)
			t.Fail()
		}
	}

	if sprite.IsScanlineDrawQueueEmpty() != true {
		t.Log("Expected draw queue to be empty")
		t.Fail()
	}
}

func TestSprite8x16UsesEvenOddTilePair(t *testing.T) {
	sprite := NewSprite8x16()
	for _, tile := range []byte{0x24, 0x25, 0xFF} {
		sprite.UpdateSprite(0xFE02, tile)

		if top, bottom := sprite.GetTileID(0), sprite.GetTileID(1); top != int(tile&0xFE) || bottom != top+1 {
			t.Errorf("tile index %02X gives tiles %02X and %02X, want %02X and %02X",
				tile, top, bottom, tile&0xFE, tile|0x01)
		}
	}
}

func TestSpriteSizeChangesUseCurrentOAM(t *testing.T) {
	g := NewGPU()
	g.Write(LCDC, 0x04) // 8x16 objects.
	for offset, value := range []byte{40, 24, 0x25, 0x6B} {
		g.Write(0xFE00+types.Word(offset), value)
	}

	g.Write(LCDC, 0x00) // 8x8 objects, with no intervening OAM writes.
	small := g.sprites8x8[0]
	if attrs := small.SpriteAttributes(); attrs.X != 24 || attrs.Y != 40 || attrs.CGBPaletteNo != 3 {
		t.Fatalf("8x8 object has stale attributes: %+v", attrs)
	}
	if tile := small.GetTileID(0); tile != 0x25 {
		t.Fatalf("8x8 tile = %02x, want 25", tile)
	}

	g.Write(0xFE02, 0x31)
	g.Write(LCDC, 0x04)
	large := g.sprites8x16[0]
	if top, bottom := large.GetTileID(0), large.GetTileID(1); top != 0x30 || bottom != 0x31 {
		t.Fatalf("8x16 tiles = %02x/%02x, want 30/31", top, bottom)
	}
}

func TestRestoreRebuildsSpriteAttributesFromOAM(t *testing.T) {
	g := NewGPU()
	g.Write(LCDC, 0x04)
	g.Write(0xFE01, 24)
	g.Write(0xFE02, 0x25)
	g.sprites8x16[0].PushScanlines(16, 2)
	state := g.Snapshot()
	state.Sprites8x8[0] = spriteState{} // An older snapshot could leave the inactive size stale.

	restored := NewGPU()
	restored.Restore(&state)
	small := restored.sprites8x8[0]
	if x, tile := small.SpriteAttributes().X, small.GetTileID(0); x != 24 || tile != 0x25 {
		t.Fatalf("restored 8x8 object has X=%d and tile %02x, want X=24 and tile 25", x, tile)
	}
	if scanline, tileLine := restored.sprites8x16[0].PopScanline(); scanline != 16 || tileLine != 0 {
		t.Fatalf("restored draw queue starts at scanline %d, tile line %d, want 16 and 0", scanline, tileLine)
	}
}

func TestCGBSpriteOverlapUsesFirstOpaqueOAMPixel(t *testing.T) {
	g := NewGPU()
	g.RunningColorGBHardware = true
	g.Write(LCDC, 0x03)
	g.ly = 8

	red := CGBColor(0x001F)
	green := CGBColor(0x03E0)
	blue := CGBColor(0x7C00).ToRGB()
	g.cgbObjectPalettes[0][1] = red
	g.cgbObjectPalettes[1][1] = green
	g.Write(0x8000, 0xA0) // Opaque at x=0 and x=2.
	g.Write(0x8010, 0xFF)
	for offset, value := range []byte{24, 8, 0, 0x80, 24, 8, 1, 1} {
		g.Write(0xFE00+types.Word(offset), value)
	}
	g.rawScreenDotData[8][2] = 1
	g.screenData[8][2] = blue

	g.RenderSpritesOnScanline()
	for x, want := range []types.RGB{red.ToRGB(), green.ToRGB(), blue} {
		if got := g.screenData[8][x]; got != want {
			t.Errorf("pixel %d = %+v, want %+v", x, got, want)
		}
	}
}
