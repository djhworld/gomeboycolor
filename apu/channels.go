package apu

const (
	pulseMaxLength = 64
	waveMaxLength  = 256
	noiseMaxLength = 64
	periodLimit    = 2048
)

type channelState struct {
	active         bool
	lengthCounter  int
	dotsToNextStep int
}

func (c *channelState) disableIfDACOff(dacEnabled bool) {
	if !dacEnabled {
		c.active = false
	}
}

func (c *channelState) loadLength(reg byte, maxLength int) {
	c.lengthCounter = maxLength - (int(reg) & (maxLength - 1))
}

// updateLengthOnControlWrite reports whether the write triggers the channel.
func (c *channelState) updateLengthOnControlWrite(previous, control byte, maxLength int, nextStepSkipsLength bool) bool {
	tickLengthNow := control&lengthEnableBit != 0 && nextStepSkipsLength
	if tickLengthNow && previous&lengthEnableBit == 0 {
		c.clockLength()
	}
	if control&triggerBit == 0 {
		return false
	}
	if c.lengthCounter == 0 {
		c.lengthCounter = maxLength
		if tickLengthNow {
			c.lengthCounter--
		}
	}
	return true
}

func (c *channelState) clockLengthIfEnabled(control byte) {
	if control&lengthEnableBit != 0 {
		c.clockLength()
	}
}

func (c *channelState) clockLength() {
	if c.lengthCounter > 0 {
		c.lengthCounter--
		if c.lengthCounter == 0 {
			c.active = false
		}
	}
}

func (c *channelState) timerExpired(dots int) bool {
	if !c.active {
		return false
	}
	c.dotsToNextStep -= dots
	return c.dotsToNextStep <= 0
}

// reloadTimer returns the number of waveform steps since the last update.
func (c *channelState) reloadTimer(stepPeriod int) int {
	steps := 1 + (-c.dotsToNextStep / stepPeriod)
	c.dotsToNextStep += steps * stepPeriod
	return steps
}

func periodValue(low, control byte) int {
	high := control & periodHighMask
	return int(low) | int(high)<<8
}

type pulseChannel struct {
	channelState
	dutyStep uint
	envelope volumeEnvelope
}

// Each bit is the output of one step of the eight-step duty pattern.
var dutyPatterns = [...]byte{0x80, 0x81, 0xE1, 0x7E}

func (p *pulseChannel) trigger(period int, envelope byte) {
	p.active = envelopeDACEnabled(envelope)
	p.dotsToNextStep = (periodLimit - period) * 4
	p.envelope.trigger(envelope)
}

func (p *pulseChannel) advance(dots, period int) {
	if p.timerExpired(dots) {
		steps := p.reloadTimer((periodLimit - period) * 4)
		p.dutyStep = (p.dutyStep + uint(steps)) % 8
	}
}

func (p *pulseChannel) level(lengthDuty byte) int {
	duty := lengthDuty >> 6
	if p.active && dutyPatterns[duty]&(1<<p.dutyStep) != 0 {
		return p.envelope.volume
	}
	return 0
}

type waveChannel struct {
	channelState
	sampleIndex uint
	sample      byte
}

func waveDACEnabled(reg byte) bool { return reg&0x80 != 0 }

func (w *waveChannel) trigger(period int, dac byte) {
	w.active = waveDACEnabled(dac)
	w.dotsToNextStep = (periodLimit - period) * 2
	w.sampleIndex = 0
}

func (w *waveChannel) advance(dots, period int, waveRAM *[16]byte) {
	if w.timerExpired(dots) {
		steps := w.reloadTimer((periodLimit - period) * 2)
		w.sampleIndex = (w.sampleIndex + uint(steps)) % 32

		// Wave RAM packs two four-bit samples into each byte, high nibble first.
		packed := waveRAM[w.sampleIndex/2]
		if w.sampleIndex%2 == 0 {
			packed >>= 4
		}
		w.sample = packed & 0x0F
	}
}

func (w *waveChannel) level(volume byte) int {
	if !w.active {
		return 0
	}
	shift := [...]uint{4, 0, 1, 2} // mute, full, half, quarter
	return int(w.sample >> shift[(volume>>5)&3])
}

type noiseChannel struct {
	channelState
	shiftRegister uint16
	envelope      volumeEnvelope
}

var noiseDivisors = [...]int{8, 16, 32, 48, 64, 80, 96, 112}

func noiseStepPeriod(polynomial byte) int {
	return noiseDivisors[polynomial&7] << (polynomial >> 4)
}

func (n *noiseChannel) trigger(polynomial, envelope byte) {
	n.active = envelopeDACEnabled(envelope)
	n.dotsToNextStep = noiseStepPeriod(polynomial)
	n.shiftRegister = 0x7FFF
	n.envelope.trigger(envelope)
}

func (n *noiseChannel) advance(dots int, polynomial byte) {
	if !n.timerExpired(dots) {
		return
	}
	steps := n.reloadTimer(noiseStepPeriod(polynomial))
	if polynomial>>4 >= 14 {
		return
	}

	shortMode := polynomial&8 != 0
	for ; steps > 0; steps-- {
		// Feed the XOR of the two low bits back into the shift register.
		feedback := (n.shiftRegister ^ (n.shiftRegister >> 1)) & 1
		n.shiftRegister = n.shiftRegister>>1 | feedback<<14
		if shortMode {
			n.shiftRegister = n.shiftRegister&^(1<<6) | feedback<<6
		}
	}
}

func (n *noiseChannel) level() int {
	if n.active && n.shiftRegister&1 == 0 {
		return n.envelope.volume
	}
	return 0
}

type volumeEnvelope struct {
	volume   int
	ticksDue int
}

func envelopeDACEnabled(reg byte) bool { return reg&0xF8 != 0 }

func (e *volumeEnvelope) trigger(reg byte) {
	e.volume = int(reg >> 4)
	e.ticksDue = int(reg & 7)
}

func (e *volumeEnvelope) clock(active bool, reg byte) {
	pace := int(reg & 7)
	if !active || pace == 0 || e.ticksDue == 0 {
		return
	}
	e.ticksDue--
	if e.ticksDue != 0 {
		return
	}
	nextVolume := e.volume - 1
	if reg&8 != 0 {
		nextVolume = e.volume + 1
	}
	if nextVolume >= 0 && nextVolume <= 15 {
		e.volume = nextVolume
		e.ticksDue = pace
	}
}
