package apu

import "github.com/djhworld/gomeboycolor/types"

const (
	firstRegister types.Word = 0xFF10
	masterVolume  types.Word = 0xFF24
	panning       types.Word = 0xFF25
	power         types.Word = 0xFF26
	waveStart     types.Word = 0xFF30

	powerBit        = 0x80
	triggerBit      = 0x80
	lengthEnableBit = 0x40
	periodHighMask  = 0x07
)

// Offsets from FF10, in hardware register order.
const (
	pulse1Sweep = iota
	pulse1LengthDuty
	pulse1Envelope
	pulse1PeriodLow
	pulse1Control
	unusedFF15
	pulse2LengthDuty
	pulse2Envelope
	pulse2PeriodLow
	pulse2Control
	waveDAC
	waveLength
	waveLevel
	wavePeriodLow
	waveControl
	unusedFF1F
	noiseLength
	noiseEnvelope
	noisePolynomial
	noiseControl
	mixerVolume
	mixerPanning
	registerCount
)

// Unused and write-only bits read back as ones.
var readMasks = [registerCount]byte{
	0x80, 0x3F, 0x00, 0xFF, 0xBF, // FF10–FF14: pulse 1
	0xFF, 0x3F, 0x00, 0xFF, 0xBF, // FF15–FF19: unused, then pulse 2
	0x7F, 0xFF, 0x9F, 0xFF, 0xBF, // FF1A–FF1E: wave
	0xFF, 0xFF, 0x00, 0x00, 0xBF, // FF1F–FF23: unused, then noise
	0x00, 0x00, // FF24–FF25: mixer
}

func (a *APU) Read(addr types.Word) byte {
	switch {
	case addr >= waveStart && addr < waveStart+16:
		return a.waveRAM[addr-waveStart]
	case addr == power:
		return a.readStatus()
	case addr >= firstRegister && addr < power:
		index := addr - firstRegister
		return a.registers[index] | readMasks[index]
	default:
		return 0xFF
	}
}

func (a *APU) readStatus() byte {
	status := byte(0x70)
	if a.powered {
		status |= powerBit
	}
	active := [...]bool{a.pulse1.active, a.pulse2.active, a.wave.active, a.noise.active}
	for channel, enabled := range active {
		if enabled {
			status |= 1 << channel
		}
	}
	return status
}

func (a *APU) Write(addr types.Word, value byte) {
	a.flushDots()
	switch {
	case addr >= waveStart && addr < waveStart+16:
		a.waveRAM[addr-waveStart] = value
	case addr == power:
		a.setPower(value&powerBit != 0)
	case a.powered && addr >= firstRegister && addr < power:
		a.writeRegister(int(addr-firstRegister), value)
	}
}

func (a *APU) setPower(on bool) {
	if a.powered == on {
		return
	}
	if on {
		a.frameStep = 0
	} else {
		a.registers = [registerCount]byte{}
		a.pulse1 = pulseChannel{}
		a.pulse2 = pulseChannel{}
		a.wave = waveChannel{}
		a.noise = noiseChannel{}
		a.sweep = frequencySweep{}
	}
	a.powered = on
}

func (a *APU) writeRegister(index int, value byte) {
	if index == unusedFF15 || index == unusedFF1F {
		return
	}
	prev := a.registers[index]
	a.registers[index] = value
	reg := &a.registers
	// Enabling length before a step that skips the length clock causes
	// an immediate length tick. A trigger that reloads length also loses one tick.
	nextStepSkipsLength := a.frameStep%2 != 0

	switch index {
	case pulse1Sweep:
		if a.sweep.subtractionUsed && prev&sweepDecreaseBit != 0 && value&sweepDecreaseBit == 0 {
			a.pulse1.active = false
		}
	case pulse1LengthDuty:
		a.pulse1.loadLength(value, pulseMaxLength)
	case pulse2LengthDuty:
		a.pulse2.loadLength(value, pulseMaxLength)
	case waveLength:
		a.wave.loadLength(value, waveMaxLength)
	case noiseLength:
		a.noise.loadLength(value, noiseMaxLength)
	case pulse1Envelope:
		a.pulse1.disableIfDACOff(envelopeDACEnabled(value))
	case pulse2Envelope:
		a.pulse2.disableIfDACOff(envelopeDACEnabled(value))
	case waveDAC:
		a.wave.disableIfDACOff(waveDACEnabled(value))
	case noiseEnvelope:
		a.noise.disableIfDACOff(envelopeDACEnabled(value))
	case pulse1Control:
		if a.pulse1.updateLengthOnControlWrite(prev, value, pulseMaxLength, nextStepSkipsLength) {
			period := periodValue(reg[pulse1PeriodLow], value)
			a.pulse1.trigger(period, reg[pulse1Envelope])
			a.sweep.trigger(&a.pulse1, reg[pulse1Sweep], period)
		}
	case pulse2Control:
		if a.pulse2.updateLengthOnControlWrite(prev, value, pulseMaxLength, nextStepSkipsLength) {
			a.pulse2.trigger(periodValue(reg[pulse2PeriodLow], value), reg[pulse2Envelope])
		}
	case waveControl:
		if a.wave.updateLengthOnControlWrite(prev, value, waveMaxLength, nextStepSkipsLength) {
			a.wave.trigger(periodValue(reg[wavePeriodLow], value), reg[waveDAC])
		}
	case noiseControl:
		if a.noise.updateLengthOnControlWrite(prev, value, noiseMaxLength, nextStepSkipsLength) {
			a.noise.trigger(reg[noisePolynomial], reg[noiseEnvelope])
		}
	}
}
