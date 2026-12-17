package cartridge

import "testing"

func TestLargeMBC5ROMBanks(t *testing.T) {
	for _, tc := range []struct {
		name     string
		sizeID   byte
		size     int
		highBank byte
	}{
		{name: "4 MiB", sizeID: 0x07, size: 4 << 20, highBank: 0x01},
		{name: "8 MiB", sizeID: 0x08, size: 8 << 20, highBank: 0x02},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rom := make([]byte, tc.size)
			rom[0x0147] = MBC_5_RAM_BATT
			rom[0x0148] = tc.sizeID
			rom[0] = 0xA0
			rom[0x4000] = 0x01
			rom[tc.size-0x4000] = 0xFE
			if tc.sizeID == 0x08 {
				rom[0x101*0x4000] = 0x02
			}

			cart, err := NewCartridge(tc.name, rom)
			if err != nil {
				t.Fatal(err)
			}
			if cart.ROMSize != tc.size {
				t.Fatalf("ROM size = %d, want %d", cart.ROMSize, tc.size)
			}
			if _, err := NewCartridge(tc.name, rom[:len(rom)-1]); err == nil {
				t.Fatal("truncated ROM loaded successfully")
			}

			mbc := cart.MBC
			checkBank := func(want byte) {
				t.Helper()
				if got := mbc.Read(0x4000); got != want {
					t.Fatalf("switchable bank marker = %#02x, want %#02x", got, want)
				}
			}
			checkBank(0x01)
			mbc.Write(0x3000, 1)
			checkBank(tc.highBank)
			mbc.Write(0x2000, 0xFF)
			checkBank(0xFE)
			mbc.Write(0x3000, 0)
			mbc.Write(0x2000, 0)
			checkBank(0xA0)
		})
	}
}
