package cpu

import "github.com/djhworld/gomeboycolor/types"

type State struct {
	PC                      types.Word
	SP                      types.Word
	Registers               Registers
	InterruptsEnabled       bool
	PCJumped                bool
	Halted                  bool
	InterruptFlagBeforeHalt byte
	Speed                   int
	SpeedSwitchCycles       int
	LastInstructionCycles   int
	Opcode                  byte
	CBPrefix                bool
	InvalidOpcode           bool
	Operands                [2]byte
}

func (c *GbcCPU) Snapshot() State {
	instruction := c.CurrentInstruction.Instruction
	return State{
		PC:                      c.PC,
		SP:                      c.SP,
		Registers:               c.R,
		InterruptsEnabled:       c.InterruptsEnabled,
		PCJumped:                c.PCJumped,
		Halted:                  c.Halted,
		InterruptFlagBeforeHalt: c.InterruptFlagBeforeHalt,
		Speed:                   c.Speed,
		SpeedSwitchCycles:       c.speedSwitchCycles,
		LastInstructionCycles:   c.LastInstrCycle.M,
		Opcode:                  instruction.Opcode,
		CBPrefix:                instruction == InstructionsCB[instruction.Opcode],
		InvalidOpcode:           instruction == EMPTY_INSTRUCTION,
		Operands:                c.CurrentInstruction.Operands,
	}
}

func (s State) Valid() bool {
	return (s.Speed == 1 || s.Speed == 2) &&
		s.SpeedSwitchCycles >= 0 && s.SpeedSwitchCycles <= speedSwitchPauseCycles
}

func (c *GbcCPU) Restore(state State) {
	c.PC = state.PC
	c.SP = state.SP
	c.R = state.Registers
	c.InterruptsEnabled = state.InterruptsEnabled
	c.PCJumped = state.PCJumped
	c.Halted = state.Halted
	c.InterruptFlagBeforeHalt = state.InterruptFlagBeforeHalt
	c.Speed = state.Speed
	c.speedSwitchCycles = state.SpeedSwitchCycles
	c.LastInstrCycle = Clock{M: state.LastInstructionCycles}
	instruction := Instructions[state.Opcode]
	switch {
	case state.InvalidOpcode:
		instruction = EMPTY_INSTRUCTION
	case state.CBPrefix:
		instruction = InstructionsCB[state.Opcode]
	}
	c.CurrentInstruction = &CurrentInstruction{Instruction: instruction, Operands: state.Operands}
}
