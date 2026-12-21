package gbc

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/djhworld/gomeboycolor/gpu"
	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/djhworld/gomeboycolor/types"
)

type legacyFrameIO struct {
	bootAudioIO
	frames chan *types.Screen
}

func (i *legacyFrameIO) GetScreenOutputChannel() chan *types.Screen { return i.frames }

func TestLegacyFrameReceiverCanRetainSnapshots(t *testing.T) {
	emu := newClockTestEmulator(t, 0xC3, 0, 0)
	handler := &legacyFrameIO{frames: make(chan *types.Screen, 1)}
	emu.io = handler
	emu.linkFrameOutput()
	emu.mmu.WriteByteAt(gpu.LCDC, 0x91)
	emu.mmu.WriteByteAt(gpu.BGP, 0xE4)
	emu.doFrame()
	first := <-handler.frames
	firstPixel := (*first)[0][0]

	emu.mmu.WriteByteAt(0x8000, 0x80)
	emu.doFrame()
	second := <-handler.frames
	if first == second || firstPixel == (*second)[0][0] || firstPixel != (*first)[0][0] {
		t.Fatal("legacy receiver did not get distinct, stable frame snapshots")
	}
}

type slowFrameDisplay struct {
	drawing chan struct{}
	release chan struct{}
}

func (d slowFrameDisplay) DrawFrame(*types.Screen) {
	close(d.drawing)
	<-d.release
}

func (slowFrameDisplay) Stop() {}

func TestFrameStopUnblocksEmulatorWhileDisplayIsDrawing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		emu := newClockTestEmulator(t, 0xC3, 0, 0)
		display := slowFrameDisplay{drawing: make(chan struct{}), release: make(chan struct{}, 1)}
		core := inputoutput.NewCoreIO(60, false, func(float32) {}, display)
		core.EnableFrameReuse()
		core.OnCloseHandler = emu.onClose
		emu.io = &vblankIO{CoreIO: core}
		emu.linkFrameOutput()
		emu.mmu.WriteByteAt(gpu.LCDC, 0x91)

		ioDone, emulatorDone := make(chan struct{}), make(chan struct{})
		go func() {
			emu.RunIO()
			close(ioDone)
		}()
		go func() {
			emu.Run(func(frame func()) { frame() })
			close(emulatorDone)
		}()
		t.Cleanup(core.RequestStop)
		t.Cleanup(func() { close(display.release) })

		<-display.drawing
		// The emulator reaches the next VBlank and waits for the held buffer.
		synctest.Wait()
		core.RequestStop()
		select {
		case <-emulatorDone:
		case <-time.After(time.Second):
			t.Fatal("emulator did not stop while the display held its frame")
		}
		display.release <- struct{}{}
		<-ioDone
	})
}

type vblankIO struct{ *inputoutput.CoreIO }

func (*vblankIO) Init(string, int, func()) error { return nil }
