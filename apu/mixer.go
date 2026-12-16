package apu

const (
	pulse1 = iota
	pulse2
	wave
	noise
)

func (a *APU) emitSample() {
	reg := &a.registers
	levels := [4]int{
		pulse1: dacLevel(envelopeDACEnabled(reg[pulse1Envelope]), a.pulse1.level(reg[pulse1LengthDuty])),
		pulse2: dacLevel(envelopeDACEnabled(reg[pulse2Envelope]), a.pulse2.level(reg[pulse2LengthDuty])),
		wave:   dacLevel(waveDACEnabled(reg[waveDAC]), a.wave.level(reg[waveLevel])),
		noise:  dacLevel(envelopeDACEnabled(reg[noiseEnvelope]), a.noise.level()),
	}

	pan := reg[mixerPanning]
	var left, right int
	for channel, level := range levels {
		if pan&(0x10<<channel) != 0 {
			left += level
		}
		if pan&(1<<channel) != 0 {
			right += level
		}
	}

	volume := reg[mixerVolume]
	left *= int((volume>>4)&7) + 1
	right *= int(volume&7) + 1
	a.buffer[a.bufferUsed] = a.filterDC(0, left)
	a.buffer[a.bufferUsed+1] = a.filterDC(1, right)
	a.bufferUsed += 2

	if a.bufferUsed == len(a.buffer) {
		a.output(a.buffer[:])
		a.bufferUsed = 0
	}
}

// An enabled DAC turns the digital range [0, 15] into [15, -15].
// A disabled DAC contributes zero to the mixer.
func dacLevel(enabled bool, digital int) int {
	if !enabled {
		return 0
	}
	return 15 - 2*digital
}

func (a *APU) filterDC(side, level int) int16 {
	const dcTrackingRate = 0.005
	const pcmGain = 30 // leaves headroom for filter transients

	filtered := float64(level) - a.dcBias[side]
	a.dcBias[side] += filtered * dcTrackingRate
	return int16(filtered * pcmGain)
}
