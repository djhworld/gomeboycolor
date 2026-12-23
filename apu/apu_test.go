package apu

import (
	"reflect"
	"testing"

	"github.com/djhworld/gomeboycolor/types"
)

func TestStereoOutputFromEachChannel(t *testing.T) {
	tests := []struct {
		name    string
		channel int
		writes  map[types.Word]byte
		trigger types.Word
		value   byte
	}{
		{"pulse with sweep", pulse1, map[types.Word]byte{0xFF11: 0x80, 0xFF12: 0xF0, 0xFF13: 0xD6}, 0xFF14, 0x86},
		{"pulse", pulse2, map[types.Word]byte{0xFF16: 0x80, 0xFF17: 0xF0, 0xFF18: 0xD6}, 0xFF19, 0x86},
		{"wave", wave, map[types.Word]byte{0xFF1A: 0x80, 0xFF1C: 0x20, 0xFF1D: 0xD6, 0xFF32: 0xFF}, 0xFF1E, 0x86},
		{"noise", noise, map[types.Word]byte{0xFF21: 0xF0, 0xFF22: 0x25}, 0xFF23, 0x80},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			a := NewAPU()
			a.Write(power, 0x80)
			a.Write(masterVolume, 0x77)
			a.Write(panning, 0x10<<test.channel)
			for addr, value := range test.writes {
				a.Write(addr, value)
			}
			a.Write(test.trigger, test.value)
			if a.Read(power)&(1<<test.channel) == 0 {
				t.Fatal("trigger did not activate the channel")
			}

			var high, low int16
			a.SetOutput(func(samples []int16) {
				for i := 0; i < len(samples); i += 2 {
					if samples[i+1] != 0 {
						t.Fatal("a left-only channel appeared in the right output")
					}
					if samples[i] > high {
						high = samples[i]
					}
					if samples[i] < low {
						low = samples[i]
					}
				}
			})
			a.Step(ClockRate / 16)
			if high <= 0 || low >= 0 {
				t.Fatalf("expected an oscillating signal, got range %d to %d", low, high)
			}
		})
	}
}

func TestPowerAndLength(t *testing.T) {
	a := NewAPU()
	a.Write(0xFF12, 0xF0)
	a.Write(waveStart, 0xAB)
	a.Write(power, 0x80)
	if got := a.Read(0xFF12); got != 0 {
		t.Fatalf("write while powered off took effect: %#x", got)
	}

	a.Write(0xFF11, 0x3F)
	a.Write(0xFF12, 0xF0)
	a.Write(0xFF14, 0xC0)
	if got := a.Read(power); got != 0xF1 {
		t.Fatalf("status after trigger = %#x, want 0xf1", got)
	}
	a.Step(ClockRate / 512)
	if got := a.Read(power); got != 0xF0 {
		t.Fatalf("status after length expiration = %#x, want 0xf0", got)
	}

	a.Write(power, 0)
	if a.Read(0xFF12) != 0 || a.Read(waveStart) != 0xAB {
		t.Fatal("powering off should clear control registers and preserve wave RAM")
	}
}

func TestZeroShiftSweep(t *testing.T) {
	const (
		nr10 = 0xFF10
		nr12 = 0xFF12
		nr14 = 0xFF14

		addition    = 0x10 // Pace 1, shift 0.
		subtraction = 0x18
		firstSweep  = 3 * frameSequencerPeriod // Sequencer step 2.
	)

	tests := []struct {
		name                   string
		direction              byte
		dots                   int
		activeBeforeModeChange bool
		activeAfterModeChange  bool
	}{
		{"subtraction before first sweep", subtraction, firstSweep - 1, true, true},
		{"subtraction after first sweep", subtraction, firstSweep, true, false},
		{"addition overflow", addition, firstSweep, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			a := NewAPU()
			a.Write(power, 0x80)
			a.Write(nr12, 0xF0)
			a.Write(nr10, test.direction)
			a.Write(nr14, 0x84) // Trigger at period 0x400.
			if a.Read(power)&1 == 0 {
				t.Fatal("shift-zero trigger should leave pulse 1 active")
			}

			a.Step(test.dots)
			if active := a.Read(power)&1 != 0; active != test.activeBeforeModeChange {
				t.Fatalf("pulse 1 active after stepping = %t, want %t", active, test.activeBeforeModeChange)
			}
			if period := periodValue(a.registers[pulse1PeriodLow], a.registers[pulse1Control]); period != 0x400 {
				t.Fatalf("shift-zero sweep changed period to %#x", period)
			}

			a.Write(nr10, addition)
			if active := a.Read(power)&1 != 0; active != test.activeAfterModeChange {
				t.Fatalf("pulse 1 active after switching to addition = %t, want %t", active, test.activeAfterModeChange)
			}
		})
	}
}

func TestSampleClock(t *testing.T) {
	a := NewAPU()
	delivered := 0
	a.SetOutput(func(samples []int16) { delivered += len(samples) / 2 })
	for remaining := ClockRate; remaining > 0; {
		dots := 13
		if remaining < dots {
			dots = remaining
		}
		a.Step(dots)
		remaining -= dots
	}
	if frames := delivered + a.bufferUsed/2; frames != SampleRate {
		t.Fatalf("one second produced %d sample frames, want %d", frames, SampleRate)
	}
}

func TestDeferredWaveformAcrossWriteAndRestore(t *testing.T) {
	newWave := func() *APU {
		a := NewAPU()
		a.SetOutput(func([]int16) {})
		a.Write(power, 0x80)
		a.Write(masterVolume, 0x77)
		a.Write(panning, 0x44)
		a.Write(0xFF1A, 0x80)
		a.Write(0xFF1C, 0x20)
		a.Write(0xFF1D, 0xFE)
		a.Write(waveStart, 0x5F)
		a.Write(0xFF1E, 0x87)
		return a
	}
	eager, deferred := newWave(), newWave()
	eager.advance(11)
	deferred.Step(11)
	eager.Write(waveStart, 0x10)
	deferred.Write(waveStart, 0x10)
	eager.advance(13)
	deferred.Step(13)

	checkpoint := deferred.Snapshot()
	if !reflect.DeepEqual(checkpoint, eager.Snapshot()) {
		t.Fatal("snapshot lost waveform progress before the next PCM sample")
	}
	// Restore over elapsed dots from the discarded timeline.
	deferred.Step(17)
	deferred.Restore(checkpoint)
	eager.advance(77)
	deferred.Step(77)
	if !reflect.DeepEqual(deferred.Snapshot(), eager.Snapshot()) {
		t.Fatal("restored waveform or PCM differed after the sample boundary")
	}
}
