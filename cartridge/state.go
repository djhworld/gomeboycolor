package cartridge

import (
	"slices"

	"github.com/djhworld/gomeboycolor/constants"
	"github.com/djhworld/gomeboycolor/types"
)

// State contains the writable memory and bank registers of the controller.
type State struct {
	RAMBanks    [][]byte
	RAMEnabled  bool
	ROMBank     int
	RAMBank     int
	BankingMode int
	ROMBankHigh types.Word
	ROMBankLow  types.Word
}

func (c *Cartridge) Snapshot() State {
	switch m := c.MBC.(type) {
	case *MBC1:
		return State{
			RAMBanks:    cloneBanks(m.ramBanks),
			RAMEnabled:  m.ramEnabled,
			ROMBank:     m.lowerROMBank,
			RAMBank:     m.upperBank,
			BankingMode: m.MaxMemMode,
		}
	case *MBC3:
		return State{
			RAMBanks:   cloneBanks(m.ramBanks),
			RAMEnabled: m.ramEnabled,
			ROMBank:    m.selectedROMBank,
			RAMBank:    m.selectedRAMBank,
		}
	case *MBC5:
		return State{
			RAMBanks:    cloneBanks(m.ramBanks),
			RAMEnabled:  m.ramEnabled,
			ROMBank:     m.selectedROMBank,
			RAMBank:     m.selectedRAMBank,
			ROMBankHigh: m.ROMBHigher,
			ROMBankLow:  m.ROMBLower,
		}
	default: // MBC0 has no writable state.
		return State{}
	}
}

func (s State) ValidFor(c *Cartridge) bool {
	switch m := c.MBC.(type) {
	case *MBC0:
		return len(s.RAMBanks) == 0
	case *MBC1:
		return sameBankSizes(s.RAMBanks, m.ramBanks) &&
			s.ROMBank >= 0 && s.ROMBank <= 0x1F && s.RAMBank >= 0 && s.RAMBank <= 3 &&
			(s.BankingMode == constants.SIXTEENMB_ROM_8KBRAM || s.BankingMode == constants.FOURMB_ROM_32KBRAM)
	case *MBC3:
		return sameBankSizes(s.RAMBanks, m.ramBanks) &&
			s.ROMBank >= 0 && s.ROMBank < len(m.romBanks) && s.RAMBank >= 0 && s.RAMBank <= 3
	case *MBC5:
		return sameBankSizes(s.RAMBanks, m.ramBanks) &&
			s.ROMBank >= 0 && s.ROMBank < len(m.romBanks) && s.RAMBank >= 0 && s.RAMBank <= 0x0F &&
			s.ROMBankHigh <= 1 && s.ROMBankLow <= 0xFF
	default:
		return false
	}
}

func (c *Cartridge) Restore(state State) {
	switch m := c.MBC.(type) {
	case *MBC1:
		copyBanks(m.ramBanks, state.RAMBanks)
		m.ramEnabled = state.RAMEnabled
		m.lowerROMBank = state.ROMBank
		m.upperBank = state.RAMBank
		m.MaxMemMode = state.BankingMode
	case *MBC3:
		copyBanks(m.ramBanks, state.RAMBanks)
		m.ramEnabled = state.RAMEnabled
		m.selectedROMBank = state.ROMBank
		m.selectedRAMBank = state.RAMBank
	case *MBC5:
		copyBanks(m.ramBanks, state.RAMBanks)
		m.ramEnabled = state.RAMEnabled
		m.selectedROMBank = state.ROMBank
		m.selectedRAMBank = state.RAMBank
		m.ROMBHigher = state.ROMBankHigh
		m.ROMBLower = state.ROMBankLow
	}
}

func cloneBanks(banks [][]byte) [][]byte {
	cloned := slices.Clone(banks)
	for i, bank := range banks {
		cloned[i] = slices.Clone(bank)
	}
	return cloned
}

func sameBankSizes(a, b [][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i, bank := range a {
		if len(bank) != len(b[i]) {
			return false
		}
	}
	return true
}

func copyBanks(dst, src [][]byte) {
	for i, bank := range dst {
		copy(bank, src[i])
	}
}
