package gbc

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/djhworld/gomeboycolor/apu"
	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/cpu"
	"github.com/djhworld/gomeboycolor/dma"
	"github.com/djhworld/gomeboycolor/gpu"
	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/djhworld/gomeboycolor/mmu"
	"github.com/djhworld/gomeboycolor/timer"
)

const stateVersion = 1
const maxStateBytes = 2 << 20

type stateFile struct {
	Version int             `json:"version"`
	ROMHash string          `json:"rom_sha256"`
	State   json.RawMessage `json:"state"`
}

type machineState struct {
	FrameDots  int  `json:"frame_dots"`
	StepCount  int  `json:"step_count"`
	InBootMode bool `json:"in_boot_mode"`
	ColorMode  bool `json:"color_mode"`

	CPU       *cpu.State               `json:"cpu"`
	MMU       *mmu.State               `json:"mmu"`
	GPU       *gpu.State               `json:"gpu"`
	APU       *apu.State               `json:"apu"`
	Timer     *timer.State             `json:"timer"`
	HDMA      *dma.HDMAState           `json:"hdma"`
	OAMDMA    *dma.OAMState            `json:"oam_dma"`
	Joypad    *inputoutput.JoypadState `json:"joypad"`
	Cartridge *cartridge.State         `json:"cartridge"`
}

// SaveState writes a versioned JSON snapshot. Call on the emulation goroutine
// between frames or while the emulator is paused between steps.
func (gbc *GomeboyColor) SaveState(w io.Writer) error {
	cpuState := gbc.cpu.Snapshot()
	memoryState := gbc.mmu.Snapshot()
	videoState := gbc.gpu.Snapshot()
	audioState := gbc.apu.Snapshot()
	timerState := gbc.timer.Snapshot()
	hdmaState := gbc.hDMA.Snapshot()
	oamState := gbc.oamDMA.Snapshot()
	joypadState := gbc.io.GetKeyHandler().Snapshot()
	cartridgeState := gbc.cart.Snapshot()

	data, err := json.Marshal(machineState{
		FrameDots:  gbc.frameDots,
		StepCount:  gbc.stepCount,
		InBootMode: gbc.inBootMode,
		ColorMode:  gbc.config.ColorMode,
		CPU:        &cpuState,
		MMU:        &memoryState,
		GPU:        &videoState,
		APU:        &audioState,
		Timer:      &timerState,
		HDMA:       &hdmaState,
		OAMDMA:     &oamState,
		Joypad:     &joypadState,
		Cartridge:  &cartridgeState,
	})
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(stateFile{
		Version: stateVersion,
		ROMHash: gbc.cart.ROMHash(),
		State:   data,
	})
}

// LoadState restores a snapshot for the loaded ROM. Call on the emulation
// goroutine between frames or while the emulator is paused between steps.
func (gbc *GomeboyColor) LoadState(r io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(r, maxStateBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxStateBytes {
		return errors.New("save state exceeds the size limit")
	}

	var file stateFile
	if err := json.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("decode save state: %w", err)
	}
	if file.Version != stateVersion {
		return fmt.Errorf("unsupported save-state version %d", file.Version)
	}
	if file.ROMHash != gbc.cart.ROMHash() {
		return errors.New("save state belongs to a different ROM")
	}

	var state machineState
	if err := json.Unmarshal(file.State, &state); err != nil {
		return fmt.Errorf("decode machine state: %w", err)
	}
	if !state.valid(gbc.cart) {
		return errors.New("save state contains missing or invalid machine state")
	}

	gbc.cpu.Restore(*state.CPU)
	gbc.mmu.Restore(*state.MMU)
	gbc.gpu.Restore(state.GPU)
	gbc.apu.Restore(*state.APU)
	gbc.timer.Restore(*state.Timer)
	gbc.hDMA.Restore(*state.HDMA)
	gbc.oamDMA.Restore(*state.OAMDMA)
	gbc.io.GetKeyHandler().Restore(*state.Joypad)
	gbc.cart.Restore(*state.Cartridge)
	gbc.frameDots = state.FrameDots
	gbc.stepCount = state.StepCount
	gbc.inBootMode = state.InBootMode
	gbc.config.ColorMode = state.ColorMode
	return nil
}

func (s *machineState) valid(cart *cartridge.Cartridge) bool {
	return s.FrameDots >= 0 && s.StepCount >= 0 &&
		s.CPU != nil && s.CPU.Valid() &&
		s.MMU != nil && s.MMU.InBootMode == s.InBootMode &&
		s.GPU != nil && s.GPU.Valid() &&
		s.APU != nil && s.APU.Valid() &&
		s.Timer != nil && s.Timer.Valid() &&
		s.HDMA != nil && s.HDMA.Valid() &&
		s.OAMDMA != nil && s.OAMDMA.Valid() &&
		s.Joypad != nil &&
		s.Cartridge != nil && s.Cartridge.ValidFor(cart)
}
