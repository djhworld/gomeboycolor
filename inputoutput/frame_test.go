package inputoutput

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/djhworld/gomeboycolor/types"
)

type testFrameDisplay struct{ draw func(*types.Screen) }

func (d testFrameDisplay) DrawFrame(frame *types.Screen) { d.draw(frame) }
func (testFrameDisplay) Stop()                           {}

func awaitFrameEvent[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	select {
	case value := <-ch:
		return value
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for frame handoff")
		var zero T
		return zero
	}
}

func startFrameDisplay(t *testing.T, display testFrameDisplay, ready <-chan time.Time) (*CoreIO, <-chan struct{}) {
	t.Helper()
	done := make(chan struct{})
	core := NewCoreIO(60, false, func(float32) {}, display)
	core.EnableFrameReuse()
	core.OnCloseHandler = func() { close(done) }
	go core.run(ready)
	t.Cleanup(core.RequestStop)
	return core, done
}

func TestReusableFrameRemainsOwnedUntilDrawReturns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ready := make(chan time.Time)
		close(ready)
		drawing := make(chan struct{}, 2)
		finished := make(chan byte, 2)
		continueFirst := make(chan struct{}, 1)
		releaseFirst := func() {
			select {
			case continueFirst <- struct{}{}:
			default:
			}
		}
		var first *types.Screen
		core, done := startFrameDisplay(t, testFrameDisplay{draw: func(screen *types.Screen) {
			drawing <- struct{}{}
			if first == nil {
				first = screen
				<-continueFirst
			} else if screen != first {
				t.Error("expected the second draw to reuse the first buffer")
			}
			finished <- screen[0][0].Red
		}}, ready)
		t.Cleanup(releaseFirst)

		publish := core.FramePublisher()
		source := new(types.Screen)
		source[0][0].Red = 17
		firstPublished := make(chan bool, 1)
		go func() { firstPublished <- publish(source) }()
		if !awaitFrameEvent(t, firstPublished) {
			t.Fatal("first frame was canceled")
		}
		awaitFrameEvent(t, drawing)

		source[0][0].Red = 29
		secondPublished := make(chan bool, 1)
		go func() { secondPublished <- publish(source) }()
		synctest.Wait()
		select {
		case <-secondPublished:
			t.Fatal("second publish completed before the first draw returned")
		default:
		}
		releaseFirst()
		if got := awaitFrameEvent(t, finished); got != 17 {
			t.Fatalf("first draw saw %d, want 17", got)
		}
		if !awaitFrameEvent(t, secondPublished) {
			t.Fatal("second frame was canceled")
		}
		if got := awaitFrameEvent(t, finished); got != 29 {
			t.Fatalf("second draw saw %d, want 29", got)
		}
		core.RequestStop()
		awaitFrameEvent(t, done)
	})
}

func TestFrameStopCancelsPendingDraw(t *testing.T) {
	core, done := startFrameDisplay(t, testFrameDisplay{draw: func(*types.Screen) {
		t.Error("drew a frame without a pacing tick")
	}}, make(chan time.Time))
	published := make(chan bool, 1)
	go func() { published <- core.FramePublisher()(new(types.Screen)) }()
	if !awaitFrameEvent(t, published) {
		t.Fatal("frame was canceled before reaching the pacing wait")
	}
	core.RequestStop()
	awaitFrameEvent(t, done)

	if len(core.availableFrame) != 1 {
		t.Fatal("shutdown failed to return the received buffer")
	}
}

func TestFrameStopCancelsSendWithoutReceiver(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		core := NewCoreIO(60, false, func(float32) {}, testFrameDisplay{})
		core.EnableFrameReuse()
		published := make(chan bool, 1)
		go func() { published <- core.FramePublisher()(new(types.Screen)) }()
		synctest.Wait()
		core.RequestStop()
		if awaitFrameEvent(t, published) {
			t.Fatal("published a frame without a receiver")
		}
	})
}
