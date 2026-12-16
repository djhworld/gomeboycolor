package dma

import (
	"log"

	"github.com/djhworld/gomeboycolor/components"
	"github.com/djhworld/gomeboycolor/constants"
	"github.com/djhworld/gomeboycolor/mmu"
	"github.com/djhworld/gomeboycolor/types"
)

const (
	NAME                     string     = "HDMA"
	CGB_HDMA_SOURCE_HIGH_REG types.Word = 0xFF51
	CGB_HDMA_SOURCE_LOW_REG  types.Word = 0xFF52
	CGB_HDMA_DEST_HIGH_REG   types.Word = 0xFF53
	CGB_HDMA_DEST_LOW_REG    types.Word = 0xFF54
	CGB_HDMA_REG             types.Word = 0xFF55
	VRAMBlockDots                       = 32
)

type HDMARegisters struct {
	srcHigh byte
	srcLow  byte
	dstHigh byte
	dstLow  byte
}

type HDMATransfer struct {
	Source      types.Word
	Destination types.Word
	Length      int
}

type HDMA struct {
	running          bool
	displayOn        bool
	isHblankTransfer bool
	hblankReady      bool
	gpuMode          byte
	registers        HDMARegisters
	hdmaTransfer     HDMATransfer
	mmu              *mmu.GbcMMU
}

func NewHDMA(mmu *mmu.GbcMMU) *HDMA {
	h := new(HDMA)
	h.mmu = mmu
	h.Reset()
	return h
}

func (h *HDMA) Name() string {
	return NAME
}

func (h *HDMA) Step() {
	if !h.IsRunning() {
		return
	}

	// Write 1 block (16 bytes)
	for i := types.Word(0x0000); i < 0x0010; i++ {
		data := h.mmu.ReadByteAt(h.hdmaTransfer.Source + i)
		h.mmu.WriteByteAt(h.hdmaTransfer.Destination+i, data)
	}

	// Move src/destination forward to next block
	h.hdmaTransfer.Source += 0x0010
	h.hdmaTransfer.Destination += 0x0010

	h.hdmaTransfer.Length--
	h.hblankReady = false
	if h.hdmaTransfer.Length == 0 {
		h.running = false
	}
}

func (h *HDMA) OnGPUModeChange(mode byte) {
	if h.gpuMode != mode {
		h.hblankReady = h.displayOn && mode == constants.HBLANK_MODE
	}
	h.gpuMode = mode
}

func (h *HDMA) OnDisplayChange(on bool) {
	if h.displayOn != on {
		h.hblankReady = false
	}
	h.displayOn = on
}

// HDMA Source/Dest registers always return 0xFF when read
// Source: https://github.com/AntonioND/giibiiadvance/blob/master/docs/TCAGBD.pdf
func (h *HDMA) Read(address types.Word) byte {
	switch address {
	case CGB_HDMA_SOURCE_HIGH_REG:
	case CGB_HDMA_SOURCE_LOW_REG:
	case CGB_HDMA_DEST_HIGH_REG:
	case CGB_HDMA_DEST_LOW_REG:
		return 0xFF
	case CGB_HDMA_REG:
		remaining := byte(h.hdmaTransfer.Length-1) & 0x7F
		if h.running {
			return remaining
		}
		return 0x80 | remaining
	default:
		log.Println(NAME + "- WARN - Unsupported register in HDMA")
	}
	return 0xFF
}

func (h *HDMA) Write(address types.Word, value byte) {
	switch address {
	case CGB_HDMA_SOURCE_HIGH_REG:
		h.registers.srcHigh = value
	case CGB_HDMA_SOURCE_LOW_REG:
		// lower 4 bits are ignored
		h.registers.srcLow = value & 0xF0
	case CGB_HDMA_DEST_HIGH_REG:
		// upper 3 bits are ignored
		h.registers.dstHigh = value & 0x1F
	case CGB_HDMA_DEST_LOW_REG:
		// lower 4 bits are ignored
		h.registers.dstLow = value & 0xF0
	case CGB_HDMA_REG:
		if !h.running {
			h.startTransfer(value)
		} else if value&0x80 == 0 {
			h.running = false
		}
	}

}

func (h *HDMA) LinkIRQHandler(m components.IRQHandler) {

}

func (h *HDMA) IsRunning() bool {
	return h.running && (!h.isHblankTransfer || h.hblankReady)
}

func (h *HDMA) CanTransfer(cpuHalted bool) bool {
	return h.IsRunning() && (!h.isHblankTransfer || !cpuHalted)
}

func (h *HDMA) computeTransferLocations() {
	h.hdmaTransfer.Source = (types.Word(h.registers.srcHigh) << 8) | types.Word(h.registers.srcLow)
	h.hdmaTransfer.Destination = (types.Word(h.registers.dstHigh) << 8) | types.Word(h.registers.dstLow)

	// align destination to be at least 0x8000 (VRAM)
	// Not doing this was causing a huge pain in some ROMS
	h.hdmaTransfer.Destination |= 0x8000
}

func (h *HDMA) startTransfer(value byte) {
	h.isHblankTransfer = (value & 0x80) != 0
	// Starting HBlank DMA with the LCD off permits just the initial block.
	h.hblankReady = !h.displayOn || h.gpuMode == constants.HBLANK_MODE
	h.running = true
	h.hdmaTransfer.Length = int(value&0x7F) + 1
	h.computeTransferLocations()
}

func (h *HDMA) Reset() {
	h.hdmaTransfer = HDMATransfer{}
	h.registers = HDMARegisters{0xFF, 0xFF, 0xFF, 0xFF}
	h.isHblankTransfer = false
	h.running = false
	h.displayOn = false
	h.hblankReady = false
	h.gpuMode = constants.HBLANK_MODE
}
