package cartridge

import "testing"

func TestMBC1ROMBankSelection(t *testing.T) {
	for _, tc := range []struct {
		name       string
		bankCount  int
		low, upper byte
		mode       byte
		fixed      byte
		switchable byte
	}{
		{"power-on bank", 64, 0, 0, 0, 0, 1},
		{"Metroid II color hack startup", 64, 0, 1, 0, 0, 0x21},
		{"advanced mode", 128, 4, 3, 1, 0x60, 0x64},
		{"unconnected upper bit", 64, 4, 3, 1, 0x20, 0x24},
		{"small ROM ignores upper register", 16, 2, 3, 1, 0, 2},
		{"zero remapping precedes masking", 16, 0x10, 0, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rom := make([]byte, tc.bankCount*0x4000)
			for bank := 0; bank < tc.bankCount; bank++ {
				rom[bank*0x4000] = byte(bank)
			}
			mbc := NewMBC1(rom, len(rom), 0, false)
			mbc.Write(0x2100, tc.low)
			mbc.Write(0x4100, tc.upper)
			mbc.Write(0x6000, tc.mode)
			if got := mbc.Read(0x0000); got != tc.fixed {
				t.Errorf("fixed ROM bank = %#x, want %#x", got, tc.fixed)
			}
			if got := mbc.Read(0x4000); got != tc.switchable {
				t.Errorf("switchable ROM bank = %#x, want %#x", got, tc.switchable)
			}
		})
	}
}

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
