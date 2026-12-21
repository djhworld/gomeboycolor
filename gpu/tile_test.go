package gpu

import "testing"

func TestVRAMWritesDecodeTileRows(t *testing.T) {
	g := NewGPU()
	g.RunningColorGBHardware = true

	// Use the same tile ID in both banks and write to opposite ends of the tile.
	const tileID = 383
	const tileAddr = TILEDATA1 + tileID*16
	var want [2]decodedTile
	checkTiles := func(g *GPU) {
		t.Helper()
		for bank, tile := range want {
			if got := g.tiledata[bank][tileID]; got != tile {
				t.Errorf("bank %d tile = %v, want %v", bank, got, tile)
			}
		}
	}

	g.WriteToVideoRAM(tileAddr, 0b10101010)
	want[0][0] = [8]byte{1, 0, 1, 0, 1, 0, 1, 0}
	checkTiles(g)

	g.WriteToVideoRAM(tileAddr+1, 0b01100110)
	want[0][0] = [8]byte{1, 2, 3, 0, 1, 2, 3, 0}
	checkTiles(g)

	g.Write(CGB_VRAM_BANK_SELECT, 1)
	g.WriteToVideoRAM(tileAddr+15, 0b10101010)
	want[1][7] = [8]byte{2, 0, 2, 0, 2, 0, 2, 0}
	checkTiles(g)

	g.WriteToVideoRAM(tileAddr+14, 0b01100110)
	want[1][7] = [8]byte{2, 1, 3, 0, 2, 1, 3, 0}
	checkTiles(g)

	state := g.Snapshot()
	restored := NewGPU()
	restored.Restore(&state)
	checkTiles(restored)

	// Clearing the high byte after restore must preserve the restored low byte.
	restored.WriteToVideoRAM(tileAddr+15, 0)
	want[1][7] = [8]byte{0, 1, 1, 0, 0, 1, 1, 0}
	checkTiles(restored)
}
