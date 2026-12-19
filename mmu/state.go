package mmu

type State struct {
	InternalRAM       [8][4096]byte
	InternalRAMShadow [7680]byte
	EmptySpace        [52]byte
	ZeroPageRAM       [128]byte
	InBootMode        bool
	DMGStatusRegister byte
	DMARegister       byte
	InterruptsEnabled byte
	InterruptsFlag    byte
	WRAMBank          byte
	SpeedPreparation  byte
	ColorHardware     bool
	Serial            byte
}

func (m *GbcMMU) Snapshot() State {
	return State{
		InternalRAM:       m.internalRAM,
		InternalRAMShadow: m.internalRAMShadow,
		EmptySpace:        m.emptySpace,
		ZeroPageRAM:       m.zeroPageRAM,
		InBootMode:        m.inBootMode,
		DMGStatusRegister: m.dmgStatusRegister,
		DMARegister:       m.DMARegister,
		InterruptsEnabled: m.interruptsEnabled,
		InterruptsFlag:    m.interruptsFlag,
		WRAMBank:          m.cgbWramBankSelectedRegister,
		SpeedPreparation:  m.cgbDoubleSpeedPreparationRegister,
		ColorHardware:     m.RunningColorGBHardware,
		Serial:            m.serialTmp,
	}
}

func (m *GbcMMU) Restore(state State) {
	m.internalRAM = state.InternalRAM
	m.internalRAMShadow = state.InternalRAMShadow
	m.emptySpace = state.EmptySpace
	m.zeroPageRAM = state.ZeroPageRAM
	m.inBootMode = state.InBootMode
	m.dmgStatusRegister = state.DMGStatusRegister
	m.DMARegister = state.DMARegister
	m.interruptsEnabled = state.InterruptsEnabled
	m.interruptsFlag = state.InterruptsFlag
	m.cgbWramBankSelectedRegister = state.WRAMBank
	m.cgbDoubleSpeedPreparationRegister = state.SpeedPreparation
	m.RunningColorGBHardware = state.ColorHardware
	m.serialTmp = state.Serial
}
