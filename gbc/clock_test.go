package gbc

import (
	"fmt"
	"testing"

	"github.com/djhworld/gomeboycolor/apu"
	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/config"
	"github.com/djhworld/gomeboycolor/gpu"
	"github.com/djhworld/gomeboycolor/mmu"
	"github.com/djhworld/gomeboycolor/timer"
	"github.com/djhworld/gomeboycolor/types"
)

func newClockTestEmulator(t *testing.T, program ...byte) *GomeboyColor {
	t.Helper()
	rom := make([]byte, 0x8000)
	copy(rom, program)
	cart, err := cartridge.NewCartridge("clock test", rom)
	if err != nil {
		t.Fatal(err)
	}
	emulator := newGomeboyColor(cart, &config.Config{}, nil, &bootAudioIO{})
	emulator.mmu.LoadCartridge(cart)
	emulator.mmu.SetInBootMode(false)
	emulator.mmu.RunningColorGBHardware = true
	emulator.gpu.Step(0) // Initialize the scanline clock with the LCD off.
	return emulator
}

func TestCPUMachineCycleAdvancesFrameInDots(t *testing.T) {
	for _, speed := range []int{1, 2} {
		t.Run(fmt.Sprintf("%dx", speed), func(t *testing.T) {
			emulator := newClockTestEmulator(t)
			emulator.cpu.Speed = speed
			emulator.Step() // NOP takes one M-cycle.
			if want := 4 / speed; emulator.frameDots != want {
				t.Fatalf("advanced %d dots, want %d", emulator.frameDots, want)
			}
		})
	}
}

func TestFrameCPUVideoAndPCMClocks(t *testing.T) {
	for _, speed := range []int{1, 2} {
		t.Run(fmt.Sprintf("%dx", speed), func(t *testing.T) {
			emulator := newClockTestEmulator(t, 0xC3, 0, 0) // JP 0 takes four M-cycles.
			emulator.cpu.Speed = speed
			screen := make(chan *types.Screen, 2)
			emulator.gpu.LinkScreen(screen)
			emulator.mmu.WriteByteAt(gpu.LCDC, 0x80)
			var pcmFrames int
			emulator.SetAudioOutput(func(samples []int16) {
				pcmFrames += len(samples) / 2
			})

			const frames = 24
			for frame := 1; frame <= frames; frame++ {
				before := emulator.stepCount
				emulator.doFrame()
				if got, want := (emulator.stepCount-before)*4, 17556*speed; got != want {
					t.Fatalf("frame %d ran %d CPU M-cycles, want %d", frame, got, want)
				}
				select {
				case <-screen:
				default:
					t.Fatalf("no video output in frame %d", frame)
				}
				if len(screen) != 0 {
					t.Fatalf("extra video output in frame %d", frame)
				}
				const pcmBatchFrames = 256
				generated := int(int64(frame) * 70224 * apu.SampleRate / apu.ClockRate)
				if want := generated / pcmBatchFrames * pcmBatchFrames; pcmFrames != want {
					t.Fatalf("frame %d delivered %d PCM frames, want %d", frame, pcmFrames, want)
				}
			}
		})
	}
}

func TestFrameCarriesInstructionOvershoot(t *testing.T) {
	emulator := newClockTestEmulator(t, 0, 0xC3, 0, 0) // A five-M-cycle NOP/JP loop.
	emulator.doFrame()
	emulator.doFrame()
	if got := emulator.frameDots; got != 12 {
		t.Fatalf("after two frames carried %d dots, want 12", got)
	}
	emulator.doFrame()
	if got := emulator.frameDots; got != 8 {
		t.Fatalf("after three frames carried %d dots, want 8", got)
	}
}

func TestCGBSpeedSwitchClocks(t *testing.T) {
	emulator := newClockTestEmulator(t, 0x10, 0, 0x10, 0)
	bus := emulator.mmu
	bus.WriteByteAt(timer.TAC_REGISTER, 0x05) // TIMA falls every four M-cycles.
	for _, oldSpeed := range []int{1, 2} {
		bus.WriteByteAt(mmu.CGB_DOUBLE_SPEED_PREP_REG, 1)
		bus.WriteByteAt(timer.DIV_REGISTER, 0)
		bus.WriteByteAt(timer.TIMA_REGISTER, 0)
		before := emulator.frameDots
		emulator.Step()
		newSpeed := 3 - oldSpeed
		if got := emulator.cpu.Speed; got != newSpeed {
			t.Fatalf("speed after STOP = %d, want %d", got, newSpeed)
		}
		if got := bus.ReadByteAt(mmu.CGB_DOUBLE_SPEED_PREP_REG); got != byte(newSpeed-1)<<7 {
			t.Fatalf("KEY1 after STOP = %02x", got)
		}
		if got, want := emulator.frameDots-before, 8/oldSpeed; got != want {
			t.Fatalf("STOP elapsed %d dots, want %d", got, want)
		}
		if got := bus.ReadByteAt(timer.TIMA_REGISTER); got != 1 {
			t.Fatalf("TIMA after falling edge from DIV reset = %d, want 1", got)
		}
		pc := emulator.cpu.PC
		before = emulator.frameDots
		for range 64 {
			emulator.Step()
		}
		if div, tima := bus.ReadByteAt(timer.DIV_REGISTER), bus.ReadByteAt(timer.TIMA_REGISTER); div != 1 || tima != 17 {
			t.Fatalf("after 64 paused M-cycles DIV/TIMA = %d/%d, want 1/17", div, tima)
		}
		for range 0x20000/4 - 64 {
			emulator.Step()
		}
		if emulator.cpu.PC != pc || emulator.cpu.SpeedSwitching() {
			t.Fatal("CPU did not pause for the speed switch")
		}
		if got, want := emulator.frameDots-before, 0x20000/newSpeed; got != want {
			t.Fatalf("switch pause elapsed %d dots, want %d", got, want)
		}
		if got := bus.ReadByteAt(timer.DIV_REGISTER); got != 0 {
			t.Fatalf("DIV after complete pause = %d, want 0", got)
		}
	}
	emulator.Step()
	if emulator.cpu.PC != 5 {
		t.Fatal("CPU did not resume execution")
	}
}

func TestDIVReadAtSpeedSwitchBoundary(t *testing.T) {
	// Gambatte's speedchange_div_1 and speedchange_div_2 CGB-04C results
	// read DIV one M-cycle apart on either side of its first increment.
	for _, delay := range []int{60, 61} {
		t.Run(fmt.Sprintf("%d NOPs", delay), func(t *testing.T) {
			program := []byte{0x3E, 1, 0xE0, 0x4D, 0x10, 0} // Arm KEY1 and execute STOP.
			program = append(program, make([]byte, delay)...)
			program = append(program, 0xF0, 0x04) // LDH A, (DIV) takes three M-cycles.
			emulator := newClockTestEmulator(t, program...)
			for emulator.cpu.PC < types.Word(len(program)) && emulator.frameDots < 70224 {
				emulator.Step()
			}
			if emulator.cpu.PC != types.Word(len(program)) || emulator.cpu.Speed != 2 {
				t.Fatal("program did not finish after switching to double speed")
			}
			if got, want := emulator.cpu.R.A, byte(delay-60); got != want {
				t.Fatalf("read DIV = %d, want %d", got, want)
			}
		})
	}
}
