package gbc

import (
	"testing"

	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/config"
)

func TestCPUMachineCycleAdvancesFrameInDots(t *testing.T) {
	cart, err := cartridge.NewCartridge("clock test", make([]byte, 0x8000))
	if err != nil {
		t.Fatal(err)
	}
	emulator := newGomeboyColor(cart, &config.Config{}, nil, &bootAudioIO{})
	emulator.mmu.LoadCartridge(cart)
	emulator.mmu.SetInBootMode(false)

	for speed, wantDots := range map[int]int{1: 4, 2: 2} {
		emulator.cpu.Speed = speed
		before := emulator.cpuClockAcc
		emulator.Step() // NOP takes one M-cycle.
		if got := emulator.cpuClockAcc - before; got != wantDots {
			t.Errorf("CPU speed %dx: advanced %d dots, want %d", speed, got, wantDots)
		}
	}
}
