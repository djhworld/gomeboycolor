package dma

import "github.com/djhworld/gomeboycolor/types"

type HDMAState struct {
	Running         bool
	DisplayOn       bool
	HblankTransfer  bool
	HblankReady     bool
	GPUMode         byte
	SourceHigh      byte
	SourceLow       byte
	DestinationHigh byte
	DestinationLow  byte
	Transfer        HDMATransfer
}

func (h *HDMA) Snapshot() HDMAState {
	return HDMAState{
		Running:         h.running,
		DisplayOn:       h.displayOn,
		HblankTransfer:  h.isHblankTransfer,
		HblankReady:     h.hblankReady,
		GPUMode:         h.gpuMode,
		SourceHigh:      h.registers.srcHigh,
		SourceLow:       h.registers.srcLow,
		DestinationHigh: h.registers.dstHigh,
		DestinationLow:  h.registers.dstLow,
		Transfer:        h.hdmaTransfer,
	}
}

func (h *HDMA) Restore(state HDMAState) {
	h.running = state.Running
	h.displayOn = state.DisplayOn
	h.isHblankTransfer = state.HblankTransfer
	h.hblankReady = state.HblankReady
	h.gpuMode = state.GPUMode
	h.registers.srcHigh = state.SourceHigh
	h.registers.srcLow = state.SourceLow
	h.registers.dstHigh = state.DestinationHigh
	h.registers.dstLow = state.DestinationLow
	h.hdmaTransfer = state.Transfer
}

func (s HDMAState) Valid() bool {
	return s.GPUMode <= 3 && s.Transfer.Length >= 0 && s.Transfer.Length <= 128 &&
		(!s.Running || s.Transfer.Length > 0)
}

type OAMState struct {
	Running      bool
	NextByte     types.Word
	TransferFrom types.Word
}

func (o *OAMDMA) Snapshot() OAMState {
	return OAMState{
		Running:      o.running,
		NextByte:     o.nextByte,
		TransferFrom: o.transferFrom,
	}
}

func (o *OAMDMA) Restore(state OAMState) {
	o.running = state.Running
	o.nextByte = state.NextByte
	o.transferFrom = state.TransferFrom
}

func (s OAMState) Valid() bool {
	return s.NextByte <= oamSize && (!s.Running || s.NextByte < oamSize)
}
