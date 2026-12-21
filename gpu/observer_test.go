package gpu

import (
	"slices"
	"testing"

	"github.com/djhworld/gomeboycolor/constants"
)

type recordingObserver struct {
	modes   []byte
	display []bool
}

func (o *recordingObserver) OnGPUModeChange(mode byte) { o.modes = append(o.modes, mode) }
func (o *recordingObserver) OnDisplayChange(on bool)   { o.display = append(o.display, on) }

func TestObserverModeTransitionsAcrossLCDToggle(t *testing.T) {
	g := NewGPU()
	observer := &recordingObserver{}
	g.RegisterObserver(observer)
	for range 3 {
		g.Step(4)
	}
	g.Write(LCDC, 0x80)
	g.Write(LCDC, 0x80) // LCDC writes still notify the display observer.
	for range 24 {
		g.Step(4)
	}

	late := &recordingObserver{}
	g.RegisterObserver(late)
	if !slices.Equal(late.modes, []byte{constants.VRAMREAD_MODE}) ||
		!slices.Equal(late.display, []bool{true}) {
		t.Fatalf("observer registered during transfer got modes %v, display %v", late.modes, late.display)
	}

	g.Write(LCDC, 0)
	if len(late.modes) != 1 {
		t.Fatalf("LCDC write signalled an early mode transition: %v", late.modes)
	}
	for range 3 {
		g.Step(4)
	}
	g.Write(LCDC, 0x80)
	for range 70 {
		g.Step(4)
	}

	wantModes := []byte{
		constants.HBLANK_MODE, constants.OAMREAD_MODE, constants.VRAMREAD_MODE,
		constants.HBLANK_MODE, constants.OAMREAD_MODE, constants.VRAMREAD_MODE,
		constants.HBLANK_MODE,
	}
	if !slices.Equal(observer.modes, wantModes) {
		t.Fatalf("mode notifications = %v, want %v", observer.modes, wantModes)
	}
	if want := []bool{false, true, true, false, true}; !slices.Equal(observer.display, want) {
		t.Fatalf("display notifications = %v, want %v", observer.display, want)
	}
}

func TestObserverRegistrationAfterReset(t *testing.T) {
	g := NewGPU()
	observer := &recordingObserver{}
	g.RegisterObserver(observer)
	g.Step(4)
	g.Write(LCDC, 0x80)
	g.Step(4)
	g.Reset()
	observer.modes = nil
	observer.display = nil
	g.RegisterObserver(observer)
	g.Step(4)
	g.Write(LCDC, 0x80)
	g.Step(4)
	if !slices.Equal(observer.modes, []byte{constants.HBLANK_MODE, constants.OAMREAD_MODE}) ||
		!slices.Equal(observer.display, []bool{false, true}) {
		t.Fatalf("registration after reset got modes %v, display %v", observer.modes, observer.display)
	}
}
