package gbc

import (
	"fmt"
	"testing"

	"github.com/djhworld/gomeboycolor/constants"
	"github.com/djhworld/gomeboycolor/dma"
	"github.com/djhworld/gomeboycolor/gpu"
	"github.com/djhworld/gomeboycolor/mmu"
	"github.com/djhworld/gomeboycolor/timer"
	"github.com/djhworld/gomeboycolor/types"
)

func TestVRAMDMAClocksDuringCPUStall(t *testing.T) {
	for _, speed := range []int{1, 2} {
		t.Run(fmt.Sprintf("%dx", speed), func(t *testing.T) {
			emulator := newClockTestEmulator(t)
			emulator.cpu.Speed = speed
			bus := emulator.mmu
			bus.WriteByteAt(timer.TAC_REGISTER, 0x05)
			bus.WriteByteAt(gpu.LCDC, 0x80)
			startVRAMTransfer(emulator, 0x0E) // 15 blocks span a 456-dot scanline.
			bus.WriteByteAt(dma.DMA_TRANSFER, 0xC0)
			for block := range 15 {
				emulator.Step()
				if got, want := emulator.frameDots, (block+1)*32; got != want {
					t.Fatalf("after block %d ran %d dots, want %d", block+1, got, want)
				}
			}
			if emulator.cpu.PC != 0 {
				t.Fatal("CPU executed instructions during general-purpose DMA")
			}
			if got := bus.ReadByteAt(gpu.LY); got != 1 {
				t.Fatalf("LY after DMA = %d, want 1", got)
			}
			if got, want := bus.ReadByteAt(timer.TIMA_REGISTER), byte(30*speed); got != want {
				t.Fatalf("TIMA after DMA = %d, want %d", got, want)
			}
			if got := bus.ReadByteAt(dma.CGB_HDMA_REG); got != 0xFF {
				t.Fatalf("FF55 after DMA = %02x, want ff", got)
			}
			if got := bus.ReadByteAt(0x800F); got != 0x10 {
				t.Fatalf("VRAM byte after DMA = %02x, want 10", got)
			}
			oamBytes := min(120*speed, 160)
			if got, want := bus.ReadByteAt(0xFE00+types.Word(oamBytes-1)), byte(oamBytes); got != want {
				t.Fatalf("OAM did not advance through VRAM DMA: got %d, want %d", got, want)
			}
			if got, want := emulator.oamDMA.IsRunning(), speed == 1; got != want {
				t.Fatalf("OAM DMA active = %t, want %t", got, want)
			}
			emulator.Step()
			if emulator.cpu.PC != 1 {
				t.Fatal("CPU did not resume when general-purpose DMA completed")
			}
		})
	}
}

func TestHBlankDMAStallsOncePerScanline(t *testing.T) {
	emulator := newClockTestEmulator(t)
	bus := emulator.mmu
	bus.WriteByteAt(gpu.LCDC, 0x80)
	emulator.Step()
	startVRAMTransfer(emulator, 0x81) // Two blocks.

	for bus.ReadByteAt(gpu.STAT)&3 != constants.HBLANK_MODE && emulator.frameDots < 456 {
		emulator.Step()
	}
	if bus.ReadByteAt(0x8000) != 0 || bus.ReadByteAt(gpu.STAT)&3 != constants.HBLANK_MODE {
		t.Fatal("VRAM DMA did not wait for HBlank")
	}
	pc := emulator.cpu.PC
	before := emulator.frameDots
	emulator.Step()
	if bus.ReadByteAt(0x8000) != 1 || bus.ReadByteAt(0x8010) != 0 || emulator.cpu.PC != pc || emulator.frameDots-before != 32 {
		t.Fatal("first HBlank did not transfer one block and stall the CPU for 32 dots")
	}
	for bus.ReadByteAt(gpu.LY) == 0 && emulator.frameDots < 456 {
		emulator.Step()
	}
	if bus.ReadByteAt(0x8010) != 0 || emulator.cpu.PC == pc {
		t.Fatal("CPU should resume for the rest of the scanline before the next block")
	}
	for bus.ReadByteAt(dma.CGB_HDMA_REG) != 0xFF && emulator.frameDots < 912 {
		emulator.Step()
	}
	if bus.ReadByteAt(0x8010) != 17 || bus.ReadByteAt(gpu.LY) != 1 {
		t.Fatal("second block did not transfer during the next HBlank")
	}
}

func TestHBlankDMAWithLCDOffCopiesOnlyFirstBlock(t *testing.T) {
	emulator := newClockTestEmulator(t)
	startVRAMTransfer(emulator, 0x81)
	emulator.Step()
	emulator.Step()
	if first, second := emulator.mmu.ReadByteAt(0x8000), emulator.mmu.ReadByteAt(0x8010); first != 1 || second != 0 {
		t.Fatalf("VRAM with LCD off = %d/%d after two steps, want 1/0", first, second)
	}
	if emulator.cpu.PC != 1 || emulator.frameDots != 36 {
		t.Fatal("with LCD off, HBlank DMA should stall the CPU for just the first block")
	}
}

func TestVRAMDMAKeepsTimerInterruptRunning(t *testing.T) {
	emulator := newClockTestEmulator(t)
	bus := emulator.mmu
	bus.WriteByteAt(timer.TAC_REGISTER, 0x05)
	bus.WriteByteAt(timer.TMA_REGISTER, 0x40)
	bus.WriteByteAt(timer.TIMA_REGISTER, 0xFE)
	startVRAMTransfer(emulator, 0)

	emulator.Step() // Eight M-cycles. TIMA overflows on the last one.
	if tima, irq := bus.ReadByteAt(timer.TIMA_REGISTER), bus.ReadByteAt(constants.INTERRUPT_FLAG_ADDR); tima != 0 || irq&constants.TIMER_OVERFLOW_IRQ != 0 {
		t.Fatalf("overflow cycle TIMA/IF = %02x/%02x, want zero TIMA and no timer IRQ", tima, irq)
	}
	emulator.Step() // One NOP after the transfer. The reload and IRQ are due.
	if tima, irq := bus.ReadByteAt(timer.TIMA_REGISTER), bus.ReadByteAt(constants.INTERRUPT_FLAG_ADDR); tima != 0x40 || irq&constants.TIMER_OVERFLOW_IRQ == 0 {
		t.Fatalf("next cycle TIMA/IF = %02x/%02x, want reloaded TIMA and timer IRQ", tima, irq)
	}
}

func TestOAMDMAStartsAfterCPURegisterWrite(t *testing.T) {
	for _, speed := range []int{1, 2} {
		t.Run(fmt.Sprintf("%dx", speed), func(t *testing.T) {
			emulator := newClockTestEmulator(t, 0xE0, 0x46) // LDH (FF46), A
			emulator.cpu.Speed = speed
			emulator.cpu.R.A = 0xC0
			for offset := range types.Word(160) {
				emulator.mmu.WriteByteAt(0xC000+offset, byte(offset+1))
			}
			emulator.cpu.AdvanceClock(1000) // Idle cycles do not count.
			emulator.Step()
			if !emulator.oamDMA.IsRunning() || emulator.mmu.ReadByteAt(0xFE00) != 0 {
				t.Fatal("OAM DMA used cycles from before the register write")
			}
			before := emulator.frameDots
			for range 159 {
				emulator.Step()
			}
			if !emulator.oamDMA.IsRunning() || emulator.mmu.ReadByteAt(0xFE9F) != 0 {
				t.Fatal("OAM DMA finished before 160 M-cycles")
			}
			emulator.Step()
			if emulator.oamDMA.IsRunning() {
				t.Fatal("OAM DMA still active after 160 M-cycles")
			}
			if got, want := emulator.frameDots-before, 640/speed; got != want {
				t.Fatalf("OAM DMA took %d dots, want %d", got, want)
			}
			for offset := range types.Word(160) {
				if got, want := emulator.mmu.ReadByteAt(0xFE00+offset), byte(offset+1); got != want {
					t.Fatalf("OAM byte %d = %d, want %d", offset, got, want)
				}
			}
		})
	}
}

func TestOAMDMAContinuesAcrossSpeedSwitch(t *testing.T) {
	emulator := newClockTestEmulator(t, 0x10, 0)
	bus := emulator.mmu
	bus.WriteByteAt(0xC09F, 0xA0)
	bus.WriteByteAt(mmu.CGB_DOUBLE_SPEED_PREP_REG, 1)
	bus.WriteByteAt(dma.DMA_TRANSFER, 0xC0)
	emulator.Step() // Two normal-speed M-cycles before switching.
	for range 157 {
		emulator.Step()
	}
	if !emulator.oamDMA.IsRunning() || bus.ReadByteAt(0xFE9F) != 0 {
		t.Fatal("OAM DMA finished before transferring 160 bytes")
	}
	emulator.Step()
	if got := emulator.frameDots; got != 324 || emulator.oamDMA.IsRunning() || bus.ReadByteAt(0xFE9F) != 0xA0 {
		t.Fatalf("OAM DMA should finish after 2 normal-speed plus 158 double-speed M-cycles, elapsed %d dots", got)
	}
}

func startVRAMTransfer(emulator *GomeboyColor, control byte) {
	bus := emulator.mmu
	for offset := range types.Word(240) {
		bus.WriteByteAt(0xC000+offset, byte(offset+1))
	}
	bus.WriteByteAt(dma.CGB_HDMA_SOURCE_HIGH_REG, 0xC0)
	bus.WriteByteAt(dma.CGB_HDMA_SOURCE_LOW_REG, 0)
	bus.WriteByteAt(dma.CGB_HDMA_DEST_HIGH_REG, 0)
	bus.WriteByteAt(dma.CGB_HDMA_DEST_LOW_REG, 0)
	bus.WriteByteAt(dma.CGB_HDMA_REG, control)
}
