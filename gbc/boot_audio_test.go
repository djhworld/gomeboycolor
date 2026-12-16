package gbc

import (
	"testing"

	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/components"
	"github.com/djhworld/gomeboycolor/config"
	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/djhworld/gomeboycolor/types"
)

type bootAudioRegisters struct {
	components.Peripheral
	periodLow byte
	notes     []int
}

type bootAudioIO struct {
	inputoutput.IOHandler
	keys inputoutput.KeyHandler
}

func (i *bootAudioIO) GetKeyHandler() *inputoutput.KeyHandler { return &i.keys }

func (r *bootAudioRegisters) Write(addr types.Word, value byte) {
	r.Peripheral.Write(addr, value)
	switch addr {
	case 0xFF13:
		r.periodLow = value
	case 0xFF14:
		if value&0x80 != 0 {
			r.notes = append(r.notes, int(value&7)<<8|int(r.periodLow))
		}
	}
}

func TestBootROMTriggersBothNotes(t *testing.T) {
	const bootFrameLimit = 400
	rom := make([]byte, 0x8000)
	copy(rom[0x104:0x134], BOOTROM[0xA8:0xD8])
	for _, b := range rom[0x134:0x14D] {
		rom[0x14D] -= b + 1
	}
	cart, err := cartridge.NewCartridge("boot test", rom)
	if err != nil {
		t.Fatal(err)
	}
	emulator := newGomeboyColor(cart, &config.Config{}, nil, &bootAudioIO{})
	if ok, err := emulator.mmu.LoadBIOS(BOOTROM); !ok {
		t.Fatalf("load boot ROM: %v", err)
	}
	emulator.mmu.LoadCartridge(cart)
	emulator.gpu.LinkScreen(make(chan *types.Screen, bootFrameLimit))
	emulator.setupBoot()

	audio := &bootAudioRegisters{Peripheral: emulator.apu}
	emulator.mmu.ConnectPeripheral(audio, 0xFF13, 0xFF14)

	for emulator.cpuClockAcc < bootFrameLimit*FRAME_CYCLES && emulator.inBootMode {
		emulator.Step()
	}
	if emulator.inBootMode {
		t.Fatal("boot ROM did not finish")
	}
	if len(audio.notes) != 2 || audio.notes[0] != 0x783 || audio.notes[1] != 0x7C1 {
		t.Fatalf("boot ROM triggered periods %x, want [783 7c1]", audio.notes)
	}
}
