package apu

import "slices"

type State struct {
	Registers   [registerCount]byte
	WaveRAM     [16]byte
	Powered     bool
	Pulse1      pulseState
	Pulse2      pulseState
	Wave        waveState
	Noise       noiseState
	Sweep       sweepState
	FrameStep   int
	FrameDots   int
	SamplePhase int
	DCBias      [2]float64
	PendingPCM  []int16
}

type waveformState struct {
	Active         bool
	Length         int
	DotsToNextStep int
}

type envelopeState struct {
	Volume   int
	TicksDue int
}

type pulseState struct {
	Waveform waveformState
	DutyStep uint
	Envelope envelopeState
}

type waveState struct {
	Waveform    waveformState
	SampleIndex uint
	Sample      byte
}

type noiseState struct {
	Waveform      waveformState
	ShiftRegister uint16
	Envelope      envelopeState
}

type sweepState struct {
	ShadowPeriod    int
	TicksDue        int
	Enabled         bool
	SubtractionUsed bool
}

func (a *APU) Snapshot() State {
	// Resolve elapsed dots in a copy so snapshots keep the existing format
	// and leave live audio state untouched.
	snapshot := *a
	snapshot.flushDots()
	a = &snapshot
	return State{
		Registers:   a.registers,
		WaveRAM:     a.waveRAM,
		Powered:     a.powered,
		Pulse1:      a.pulse1.snapshot(),
		Pulse2:      a.pulse2.snapshot(),
		Wave:        waveState{a.wave.channelState.snapshot(), a.wave.sampleIndex, a.wave.sample},
		Noise:       noiseState{a.noise.channelState.snapshot(), a.noise.shiftRegister, a.noise.envelope.snapshot()},
		Sweep:       a.sweep.snapshot(),
		FrameStep:   a.frameStep,
		FrameDots:   a.frameDots,
		SamplePhase: a.samplePhase,
		DCBias:      a.dcBias,
		PendingPCM:  slices.Clone(a.buffer[:a.bufferUsed]),
	}
}

func (a *APU) Restore(state State) {
	a.pendingDots = 0
	a.registers = state.Registers
	a.waveRAM = state.WaveRAM
	a.powered = state.Powered
	a.pulse1 = state.Pulse1.channel()
	a.pulse2 = state.Pulse2.channel()
	a.wave = waveChannel{state.Wave.Waveform.channel(), state.Wave.SampleIndex, state.Wave.Sample}
	a.noise = noiseChannel{state.Noise.Waveform.channel(), state.Noise.ShiftRegister, state.Noise.Envelope.envelope()}
	a.sweep = frequencySweep{
		shadowPeriod:    state.Sweep.ShadowPeriod,
		ticksDue:        state.Sweep.TicksDue,
		enabled:         state.Sweep.Enabled,
		subtractionUsed: state.Sweep.SubtractionUsed,
	}
	a.frameStep = state.FrameStep
	a.frameDots = state.FrameDots
	a.samplePhase = state.SamplePhase
	a.dcBias = state.DCBias
	a.bufferUsed = copy(a.buffer[:], state.PendingPCM)
}

func (s State) Valid() bool {
	return s.FrameStep >= 0 && s.FrameStep < 8 &&
		s.FrameDots >= 0 && s.FrameDots < frameSequencerPeriod &&
		s.SamplePhase >= 0 && s.SamplePhase < ClockRate &&
		len(s.PendingPCM) < samplesPerBuffer && len(s.PendingPCM)%2 == 0 &&
		s.Sweep.ShadowPeriod >= 0 && s.Sweep.ShadowPeriod < periodLimit &&
		s.Pulse1.Waveform.valid() && s.Pulse2.Waveform.valid() &&
		s.Wave.Waveform.valid() && s.Noise.Waveform.valid()
}

func (s waveformState) valid() bool {
	return s.DotsToNextStep >= 0 && s.DotsToNextStep <= noiseStepPeriod(0xFF)
}

func (c channelState) snapshot() waveformState {
	return waveformState{c.active, c.lengthCounter, c.dotsToNextStep}
}

func (s waveformState) channel() channelState {
	return channelState{s.Active, s.Length, s.DotsToNextStep}
}

func (e volumeEnvelope) snapshot() envelopeState {
	return envelopeState{e.volume, e.ticksDue}
}

func (s envelopeState) envelope() volumeEnvelope {
	return volumeEnvelope{s.Volume, s.TicksDue}
}

func (p pulseChannel) snapshot() pulseState {
	return pulseState{p.channelState.snapshot(), p.dutyStep, p.envelope.snapshot()}
}

func (s pulseState) channel() pulseChannel {
	return pulseChannel{s.Waveform.channel(), s.DutyStep, s.Envelope.envelope()}
}

func (s frequencySweep) snapshot() sweepState {
	return sweepState{s.shadowPeriod, s.ticksDue, s.enabled, s.subtractionUsed}
}
