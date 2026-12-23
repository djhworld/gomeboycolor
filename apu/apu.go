package apu

import "github.com/djhworld/gomeboycolor/components"

const (
	ClockRate  = 4194304
	SampleRate = 48000

	frameSequencerPeriod = ClockRate / 512
	samplesPerBuffer     = 256 * 2 // 256 interleaved stereo frames
)

type APU struct {
	registers [registerCount]byte
	waveRAM   [16]byte
	powered   bool

	pulse1 pulseChannel
	pulse2 pulseChannel
	wave   waveChannel
	noise  noiseChannel
	sweep  frequencySweep

	frameStep   int // next step in the eight-step frame sequencer
	frameDots   int
	pendingDots int // elapsed dots before the next sample or sequencer tick

	samplePhase int // fractional PCM frame, in units of 1/ClockRate
	dcBias      [2]float64
	output      func([]int16)
	buffer      [samplesPerBuffer]int16
	bufferUsed  int
}

func NewAPU() *APU { return new(APU) }

func (a *APU) Name() string { return "APU" }

func (a *APU) LinkIRQHandler(components.IRQHandler) {}

func (a *APU) Reset() {
	*a = APU{output: a.output}
}

// SetOutput connects a synchronous consumer of interleaved stereo signed PCM
// at SampleRate. The slice is reused after the call. Set it before stepping.
func (a *APU) SetOutput(output func([]int16)) {
	a.flushDots()
	a.output = output
	a.bufferUsed = 0
}

// Step advances the APU by the same base-clock dots as the display.
func (a *APU) Step(dots int) {
	if dots <= 0 {
		return
	}
	if dots >= frameSequencerPeriod {
		a.flushDots()
		a.advance(dots)
		return
	}

	// Between these boundaries only waveform phase changes. Accumulate dots
	// until an audible sample, a sequencer tick, or a register write needs it.
	a.pendingDots += dots
	if a.frameDots+a.pendingDots >= frameSequencerPeriod ||
		a.output != nil && a.samplePhase+a.pendingDots*SampleRate >= ClockRate {
		a.flushDots()
	}
}

func (a *APU) flushDots() {
	dots := a.pendingDots
	a.pendingDots = 0
	a.advance(dots)
}

func (a *APU) advance(dots int) {
	for dots > 0 {
		// Stop at each sequencer tick and sample boundary so a big step
		// produces the same output as several small steps.
		elapsed := dots
		if untilTick := frameSequencerPeriod - a.frameDots; elapsed > untilTick {
			elapsed = untilTick
		}
		if a.output != nil {
			dotsToSample := (ClockRate - a.samplePhase + SampleRate - 1) / SampleRate
			if elapsed > dotsToSample {
				elapsed = dotsToSample
			}
		}

		if a.powered {
			reg := &a.registers
			a.pulse1.advance(elapsed, periodValue(reg[pulse1PeriodLow], reg[pulse1Control]))
			a.pulse2.advance(elapsed, periodValue(reg[pulse2PeriodLow], reg[pulse2Control]))
			a.wave.advance(elapsed, periodValue(reg[wavePeriodLow], reg[waveControl]), &a.waveRAM)
			a.noise.advance(elapsed, reg[noisePolynomial])
		}
		dots -= elapsed

		a.frameDots += elapsed
		if a.frameDots == frameSequencerPeriod {
			a.frameDots = 0
			if a.powered {
				a.clockFrameSequencer()
			}
		}

		if a.output != nil {
			a.samplePhase += elapsed * SampleRate
			if a.samplePhase >= ClockRate {
				a.samplePhase -= ClockRate
				a.emitSample()
			}
		}
	}
}

func (a *APU) clockFrameSequencer() {
	reg := &a.registers
	// Length ticks at 256 Hz, sweep at 128 Hz, and envelopes at 64 Hz.
	if a.frameStep%2 == 0 {
		a.pulse1.clockLengthIfEnabled(reg[pulse1Control])
		a.pulse2.clockLengthIfEnabled(reg[pulse2Control])
		a.wave.clockLengthIfEnabled(reg[waveControl])
		a.noise.clockLengthIfEnabled(reg[noiseControl])
	}
	if a.frameStep == 2 || a.frameStep == 6 {
		a.clockSweep()
	}
	if a.frameStep == 7 {
		a.pulse1.envelope.clock(a.pulse1.active, reg[pulse1Envelope])
		a.pulse2.envelope.clock(a.pulse2.active, reg[pulse2Envelope])
		a.noise.envelope.clock(a.noise.active, reg[noiseEnvelope])
	}
	a.frameStep = (a.frameStep + 1) % 8
}
