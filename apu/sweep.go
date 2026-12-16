package apu

const (
	sweepShiftMask   = 0x07
	sweepDecreaseBit = 0x08
	sweepPaceMask    = 0x70
)

type frequencySweep struct {
	shadowPeriod    int
	ticksDue        int
	enabled         bool
	subtractionUsed bool
}

func (s *frequencySweep) trigger(pulse *pulseChannel, reg byte, period int) {
	*s = frequencySweep{
		shadowPeriod: period,
		ticksDue:     sweepPace(reg),
		enabled:      reg&(sweepPaceMask|sweepShiftMask) != 0,
	}
	if reg&sweepShiftMask != 0 {
		s.checkNextPeriod(pulse, reg)
	}
}

func (a *APU) clockSweep() {
	pulse := &a.pulse1
	sweep := &a.sweep
	if !pulse.active || !sweep.enabled {
		return
	}

	sweep.ticksDue--
	if sweep.ticksDue != 0 {
		return
	}

	reg := a.registers[pulse1Sweep]
	sweep.ticksDue = sweepPace(reg)
	if reg&sweepPaceMask == 0 {
		return
	}

	// A zero shift still calculates and checks for overflow on a sweep tick.
	next := sweep.checkNextPeriod(pulse, reg)
	if pulse.active && reg&sweepShiftMask != 0 {
		sweep.shadowPeriod = next
		a.registers[pulse1PeriodLow] = byte(next)
		a.registers[pulse1Control] = a.registers[pulse1Control]&^periodHighMask | byte(next>>8)
		// Check the following period for overflow without applying it.
		sweep.checkNextPeriod(pulse, reg)
	}
}

func sweepPace(reg byte) int {
	pace := int((reg & sweepPaceMask) >> 4)
	if pace == 0 {
		return 8
	}
	return pace
}

// checkNextPeriod disables pulse 1 if the computed period exceeds 11 bits.
func (s *frequencySweep) checkNextPeriod(pulse *pulseChannel, reg byte) int {
	delta := s.shadowPeriod >> (reg & sweepShiftMask)
	if reg&sweepDecreaseBit != 0 {
		s.subtractionUsed = true
		return s.shadowPeriod - delta
	}

	next := s.shadowPeriod + delta
	if next >= periodLimit {
		pulse.active = false
	}
	return next
}
