package cartridge

import (
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/djhworld/gomeboycolor/constants"
	"github.com/djhworld/gomeboycolor/types"
	"github.com/djhworld/gomeboycolor/utils"
)

// Represents MBC1
type MBC1 struct {
	Name         string
	romBanks     [][]byte
	ramBanks     [][]byte
	lowerROMBank int
	upperBank    int
	hasRAM       bool
	ramEnabled   bool
	hasBattery   bool
	MaxMemMode   int
	ROMSize      int
	RAMSize      int
}

func NewMBC1(rom []byte, romSize int, ramSize int, hasBattery bool) *MBC1 {
	var m *MBC1 = new(MBC1)

	m.Name = "CARTRIDGE-MBC1"
	m.MaxMemMode = constants.SIXTEENMB_ROM_8KBRAM
	m.hasBattery = hasBattery
	m.ROMSize = romSize
	m.RAMSize = ramSize

	if ramSize > 0 {
		m.hasRAM = true
		m.ramEnabled = true
		m.ramBanks = populateRAMBanks(4)
	}

	m.romBanks = make([][]byte, romSize/0x4000)
	for bank := range m.romBanks {
		start := bank * 0x4000
		m.romBanks[bank] = rom[start : start+0x4000]
	}

	return m
}

func (m *MBC1) String() string {
	var batteryStr string
	if m.hasBattery {
		batteryStr += "Yes"
	} else {
		batteryStr += "No"
	}

	return fmt.Sprintln("\nMemory Bank Controller") +
		fmt.Sprintln(strings.Repeat("-", 50)) +
		fmt.Sprintln(utils.PadRight("ROM Banks:", 18, " "), len(m.romBanks), fmt.Sprintf("(%d bytes)", m.ROMSize)) +
		fmt.Sprintln(utils.PadRight("RAM Banks:", 18, " "), m.RAMSize/0x2000, fmt.Sprintf("(%d bytes)", m.RAMSize)) +
		fmt.Sprintln(utils.PadRight("Battery:", 18, " "), batteryStr)
}

func (m *MBC1) Write(addr types.Word, value byte) {
	switch {
	case addr >= 0x0000 && addr <= 0x1FFF:
		//when in 4/32 mode...
		if m.MaxMemMode == constants.FOURMB_ROM_32KBRAM && m.hasRAM {
			if r := value & 0x0F; r == 0x0A {
				log.Println(m.Name + ": Enabling RAM")
				m.ramEnabled = true
			} else {
				log.Println(m.Name + ": Disabling RAM")
				m.ramEnabled = false
			}
		}
	case addr >= 0x2000 && addr <= 0x3FFF:
		m.switchROMBank(int(value & 0x1F))
	case addr >= 0x4000 && addr <= 0x5FFF:
		m.switchRAMBank(int(value & 0x03))
	case addr >= 0x6000 && addr <= 0x7FFF:
		if mode := value & 0x01; mode == 0x00 {
			m.MaxMemMode = constants.SIXTEENMB_ROM_8KBRAM
			log.Println(m.Name + ": Switched MBC1 mode to 16/8")
		} else {
			m.MaxMemMode = constants.FOURMB_ROM_32KBRAM
			log.Println(m.Name + ": Switched MBC1 mode to 4/32")
		}
	case addr >= 0xA000 && addr <= 0xBFFF:
		if m.hasRAM && m.ramEnabled {
			m.ramBanks[m.ramBank()][addr-0xA000] = value
		}
	}
}

func (m *MBC1) Read(addr types.Word) byte {
	romBankMask := len(m.romBanks) - 1
	if addr < 0x4000 {
		bank := 0
		if m.MaxMemMode == constants.FOURMB_ROM_32KBRAM {
			bank = (m.upperBank << 5) & romBankMask
		}
		return m.romBanks[bank][addr]
	}

	if addr < 0x8000 {
		bank := m.lowerROMBank
		// The low register treats zero as one before the ROM address is masked.
		if bank == 0 {
			bank = 1
		}
		bank = (m.upperBank<<5 | bank) & romBankMask
		return m.romBanks[bank][addr-0x4000]
	}

	if addr >= 0xA000 && addr <= 0xBFFF && m.hasRAM && m.ramEnabled {
		return m.ramBanks[m.ramBank()][addr-0xA000]
	}

	return 0x00
}

func (m *MBC1) ramBank() int {
	// Large ROMs wire this register to ROM, while 32 KiB RAM carts use it for RAM.
	if m.MaxMemMode == constants.FOURMB_ROM_32KBRAM && m.ROMSize <= 512*1024 && m.RAMSize == 32*1024 {
		return m.upperBank
	}
	return 0
}

func (m *MBC1) switchROMBank(bank int) {
	m.lowerROMBank = bank
}

func (m *MBC1) switchRAMBank(bank int) {
	m.upperBank = bank
}

func (m *MBC1) SaveRam(writer io.Writer) error {
	if m.hasRAM && m.hasBattery {
		s := NewSave()
		err := s.Save(writer, m.ramBanks)
		s = nil
		return err
	}
	return nil
}

func (m *MBC1) LoadRam(reader io.Reader) error {
	if m.hasRAM && m.hasBattery {
		s := NewSave()
		banks, err := s.Load(reader, 4)
		if err != nil {
			return err
		}
		m.ramBanks = banks
		s = nil
	}
	return nil
}
