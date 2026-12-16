package dma

import (
	"github.com/djhworld/gomeboycolor/components"
	"github.com/djhworld/gomeboycolor/mmu"
	"github.com/djhworld/gomeboycolor/types"
)

const (
	OAMDMA_NAME  string     = "OAM-DMA"
	DMA_TRANSFER types.Word = 0xFF46
	oamSize                 = 160
)

type OAMDMA struct {
	running      bool
	nextByte     types.Word
	transferFrom types.Word
	mmu          *mmu.GbcMMU
}

func NewOAMDMA(mmu *mmu.GbcMMU) *OAMDMA {
	o := new(OAMDMA)
	o.mmu = mmu
	o.Reset()
	return o
}

func (o *OAMDMA) Name() string {
	return OAMDMA_NAME
}

// Step copies one byte per elapsed CPU M-cycle.
func (o *OAMDMA) Step(machineCycles int) {
	for range machineCycles {
		if !o.running {
			return
		}
		value := o.mmu.ReadByteAt(o.transferFrom + o.nextByte)
		o.mmu.WriteByteAt(0xFE00+o.nextByte, value)
		o.nextByte++
		if o.nextByte == oamSize {
			o.running = false
		}
	}
}

func (o *OAMDMA) Read(address types.Word) byte {
	return 0x00
}

func (o *OAMDMA) Write(address types.Word, value byte) {
	o.transferFrom = types.Word(value) << 8
	o.nextByte = 0
	o.running = true
}

func (o *OAMDMA) LinkIRQHandler(m components.IRQHandler) {
}

func (o *OAMDMA) IsRunning() bool {
	return o.running
}

func (o *OAMDMA) Reset() {
	o.running = false
	o.nextByte = 0
	o.transferFrom = 0
}
