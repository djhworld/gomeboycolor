package gbc

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/config"
	"github.com/djhworld/gomeboycolor/constants"
	"github.com/djhworld/gomeboycolor/dma"
	"github.com/djhworld/gomeboycolor/gpu"
	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/djhworld/gomeboycolor/timer"
	"github.com/djhworld/gomeboycolor/types"
)

type stateTestIO struct {
	bootAudioIO
	frames chan *types.Screen
}

func (i *stateTestIO) Init(string, int, func()) error {
	i.keys.Init(inputoutput.ControlScheme{A: 'z'})
	return nil
}

func (i *stateTestIO) GetScreenOutputChannel() chan *types.Screen { return i.frames }

func stateTestROM() []byte {
	rom := make([]byte, 0x10000)
	// INC B, RLC B, JR back to INC. Both normal and CB opcodes execute.
	copy(rom[0x100:], []byte{0x04, 0xCB, 0x00, 0x18, 0xFB})
	copy(rom[0x134:], "STATE TEST")
	rom[0x143] = 0x80 // CGB
	rom[0x147] = cartridge.MBC_5_RAM_BATT
	rom[0x148] = 1 // four ROM banks
	rom[0x149] = 4 // 128 KiB of cartridge RAM
	return rom
}

func newStateTestEmulator(t *testing.T, rom []byte, skipBoot bool) (*GomeboyColor, chan *types.Screen) {
	t.Helper()
	cart, err := cartridge.NewCartridge("state test", rom)
	if err != nil {
		t.Fatal(err)
	}
	output := &stateTestIO{frames: make(chan *types.Screen, 4)}
	emulator, err := Init(cart, nil, &config.Config{SkipBoot: skipBoot, ColorMode: true}, output)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(emulator.onClose)
	return emulator, output.frames
}

func takeState(t *testing.T, emulator *GomeboyColor) []byte {
	t.Helper()
	var output bytes.Buffer
	if err := emulator.SaveState(&output); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func TestColorHardwareFromRestoredState(t *testing.T) {
	rom := stateTestROM()
	rom[0x143] = 0 // The GPU uses monochrome rendering on either hardware mode.
	for _, tt := range []struct {
		name      string
		skipBoot  bool
		colorMode bool
	}{
		{name: "Color during boot", colorMode: true},
		{name: "Non-color during boot"},
		{name: "Color with monochrome cartridge", skipBoot: true, colorMode: true},
		{name: "Non-color after boot", skipBoot: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			original, _ := newStateTestEmulator(t, rom, tt.skipBoot)
			original.config.ColorMode = tt.colorMode
			original.setupBoot()

			restored, _ := newStateTestEmulator(t, rom, tt.skipBoot)
			restored.config.ColorMode = !tt.colorMode
			restored.setupBoot()
			if err := restored.LoadState(bytes.NewReader(takeState(t, original))); err != nil {
				t.Fatal(err)
			}
			if got := restored.ColorHardware(); got != tt.colorMode {
				t.Errorf("restored ColorHardware() = %t, want %t", got, tt.colorMode)
			}
		})
	}
}

func TestJSONStateContinuesVideoAudioAndDMA(t *testing.T) {
	rom := stateTestROM()
	original, originalFrames := newStateTestEmulator(t, rom, true)

	var originalPCM, restoredPCM []int16
	original.SetAudioOutput(func(samples []int16) { originalPCM = append(originalPCM, samples...) })

	bus := original.mmu
	bus.WriteByteAt(timer.TAC_REGISTER, 0x05)
	bus.WriteByteAt(0xFF12, 0xF2)
	bus.WriteByteAt(0xFF13, 0xAC)
	bus.WriteByteAt(0xFF14, 0x87)
	bus.WriteByteAt(gpu.LCDC, 0x93)
	bus.WriteByteAt(0xFF68, 0x80)
	bus.WriteByteAt(0xFF69, 0x1F)
	bus.WriteByteAt(0x8000, 0xFF)
	bus.WriteByteAt(0xFE00, 16)
	bus.WriteByteAt(0xFE01, 8)
	bus.WriteByteAt(0x4000, 2)
	bus.WriteByteAt(0x2000, 3)
	bus.WriteByteAt(0xA123, 0x42)
	original.io.GetKeyHandler().KeyDown('z')
	for original.frameDots < 1640 {
		original.Step()
	}

	startVRAMTransfer(original, 0x0F)
	bus.WriteByteAt(dma.DMA_TRANSFER, 0xC0)
	original.Step()
	if !original.hDMA.IsRunning() || !original.oamDMA.IsRunning() {
		t.Fatal("snapshot must capture two in-progress DMA transfers")
	}
	state := takeState(t, original)
	if !json.Valid(state) {
		t.Fatal("snapshot is not JSON")
	}

	restored, restoredFrames := newStateTestEmulator(t, rom, false)
	restored.SetAudioOutput(func(samples []int16) { restoredPCM = append(restoredPCM, samples...) })
	if err := restored.LoadState(bytes.NewReader(state)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(state, takeState(t, restored)) {
		t.Fatal("state changed across the JSON round trip")
	}
	if got := restored.mmu.ReadByteAt(0xA123); got != 0x42 {
		t.Fatalf("banked cartridge RAM = %x, want 42", got)
	}

	originalPCM = originalPCM[:0]
	for range 3 {
		original.doFrame()
		restored.doFrame()
		if len(originalFrames) != 1 || len(restoredFrames) != 1 {
			t.Fatal("expected a frame from each emulator")
		}
		want, got := <-originalFrames, <-restoredFrames
		if *want != *got {
			t.Fatal("restored video differs from uninterrupted execution")
		}
	}
	if len(originalPCM) == 0 || !slices.Equal(originalPCM, restoredPCM) {
		t.Fatal("restored PCM differs from uninterrupted execution")
	}
	if !bytes.Equal(takeState(t, original), takeState(t, restored)) {
		t.Fatal("restored machine diverged after continuing execution")
	}
}

func TestLoadStatePreservesHBlankDMAReadiness(t *testing.T) {
	rom := stateTestROM()
	original, _ := newStateTestEmulator(t, rom, true)
	original.mmu.WriteByteAt(gpu.LCDC, 0x80)
	original.Step()
	startVRAMTransfer(original, 0x81)
	for original.frameDots < 456 && !original.hDMA.IsRunning() {
		original.Step()
	}
	if !original.hDMA.IsRunning() || original.mmu.ReadByteAt(gpu.STAT)&3 != constants.HBLANK_MODE {
		t.Fatal("expected a pending DMA block in HBlank")
	}

	t.Run("pending block", func(t *testing.T) {
		restored, _ := newStateTestEmulator(t, rom, true)
		if err := restored.LoadState(bytes.NewReader(takeState(t, original))); err != nil {
			t.Fatal(err)
		}
		restored.Step()
		if got := restored.mmu.ReadByteAt(0x8000); got != 1 {
			t.Fatalf("pending DMA block copied %d, want 1", got)
		}
	})

	original.Step() // Consume the first block and save again in the same HBlank.
	t.Run("spent block", func(t *testing.T) {
		restored, _ := newStateTestEmulator(t, rom, true)
		if err := restored.LoadState(bytes.NewReader(takeState(t, original))); err != nil {
			t.Fatal(err)
		}
		bus := restored.mmu
		for bus.ReadByteAt(gpu.LY) == 0 && restored.frameDots < 456 {
			restored.Step()
		}
		if got := bus.ReadByteAt(0x8010); got != 0 {
			t.Fatalf("second DMA block copied early: %d", got)
		}
		for bus.ReadByteAt(dma.CGB_HDMA_REG) != 0xFF && restored.frameDots < 912 {
			restored.Step()
		}
		if got := bus.ReadByteAt(0x8010); got != 17 {
			t.Fatalf("second DMA block in next HBlank copied %d, want 17", got)
		}
	})
}

func TestLoadStateRejectsInvalidFilesWithoutChangingMachine(t *testing.T) {
	rom := stateTestROM()
	emulator, _ := newStateTestEmulator(t, rom, true)
	emulator.Step()
	initial := takeState(t, emulator)
	otherROM := slices.Clone(rom)
	otherROM[len(otherROM)-1] = 1 // Same title and battery-save ID.
	other, _ := newStateTestEmulator(t, otherROM, true)

	cases := []struct {
		name    string
		data    []byte
		message string
	}{
		{"different ROM", takeState(t, other), "different ROM"},
		{"unknown version", bytes.Replace(initial, []byte(`"version":1`), []byte(`"version":99`), 1), "version"},
		{"truncated JSON", initial[:len(initial)/2], "decode"},
		{"invalid CPU speed", bytes.Replace(initial, []byte(`"Speed":1`), []byte(`"Speed":0`), 1), "invalid machine state"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := emulator.LoadState(bytes.NewReader(tc.data))
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("load error = %v, want %q", err, tc.message)
			}
			if !bytes.Equal(initial, takeState(t, emulator)) {
				t.Fatal("failed load changed the running machine")
			}
		})
	}
}

func TestJSONStateRestoresNonBatteryMBC1Banking(t *testing.T) {
	rom := stateTestROM()
	rom[0x147] = cartridge.MBC_1_RAM
	rom[0x149] = 3 // 32 KiB lets MBC1 select four RAM banks.
	rom[0x8000] = 0xD2
	original, _ := newStateTestEmulator(t, rom, true)
	original.mmu.WriteByteAt(0x6000, 1)
	original.mmu.WriteByteAt(0x0000, 0x0A)
	original.mmu.WriteByteAt(0x2000, 2)
	original.mmu.WriteByteAt(0x4000, 3)
	original.mmu.WriteByteAt(0xA000, 0xAD)

	restored, _ := newStateTestEmulator(t, rom, true)
	if err := restored.LoadState(bytes.NewReader(takeState(t, original))); err != nil {
		t.Fatal(err)
	}
	if got := restored.mmu.ReadByteAt(0x4000); got != 0xD2 {
		t.Fatalf("banked ROM = %x, want d2", got)
	}
	if got := restored.mmu.ReadByteAt(0xA000); got != 0xAD {
		t.Fatalf("banked RAM = %x, want ad", got)
	}
	restored.mmu.WriteByteAt(0x4000, 0)
	if got := restored.mmu.ReadByteAt(0xA000); got != 0 {
		t.Fatalf("RAM bank 0 = %x, want 0", got)
	}
}
