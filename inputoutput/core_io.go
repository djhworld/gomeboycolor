package inputoutput

import (
	"sync"
	"time"

	"github.com/djhworld/gomeboycolor/metric"
	"github.com/djhworld/gomeboycolor/types"
)

const PREFIX string = "IO"
const SCREEN_WIDTH int = 160
const SCREEN_HEIGHT int = 144

// IOHandler interface for handling all IO interations with the emulator
type IOHandler interface {
	Init(title string, screenSize int, onCloseHandler func()) error
	GetKeyHandler() *KeyHandler
	GetScreenOutputChannel() chan *types.Screen
	GetAvgFrameRate() float32
	Run()
}

type Display interface {
	DrawFrame(*types.Screen)
	Stop()
}

// CoreIO contains all core functionality for running the IO event loop
// all sub types should extend this type
type CoreIO struct {
	OnCloseHandler func()
	KeyHandler     *KeyHandler
	StopChannel    chan int
	Headless       bool

	audioOutputChannel  chan int
	screenOutputChannel chan *types.Screen
	reusableFrames      chan *types.Screen
	availableFrame      chan *types.Screen
	stopping            chan struct{}
	stopOnce            sync.Once
	display             Display
	frameRateLock       int64
	frameRateCounter    *metric.FPSCounter
	frameRateReporter   func(float32)
}

func NewCoreIO(frameRateLock int64, headless bool, frameRateReporter func(float32), display Display) *CoreIO {
	i := new(CoreIO)
	i.KeyHandler = new(KeyHandler)
	i.StopChannel = make(chan int, 1)
	i.stopping = make(chan struct{})
	i.Headless = headless
	i.OnCloseHandler = nil

	i.screenOutputChannel = make(chan *types.Screen)
	i.audioOutputChannel = make(chan int)
	i.display = display
	i.frameRateLock = frameRateLock
	i.frameRateCounter = metric.NewFPSCounter()
	i.frameRateReporter = frameRateReporter
	return i
}

// GetScreenOutputChannel returns the channel to push screen
// change events to the IO event loop
func (i *CoreIO) GetScreenOutputChannel() chan *types.Screen {
	return i.screenOutputChannel
}

// EnableFrameReuse opts in to one reusable screen buffer. Call before
// emulator initialization, and only if DrawFrame finishes reading the screen
// before it returns.
func (i *CoreIO) EnableFrameReuse() {
	i.reusableFrames = make(chan *types.Screen)
	i.availableFrame = make(chan *types.Screen, 1)
	i.availableFrame <- new(types.Screen)
}

// FramePublisher returns the opt-in publisher, or nil for the snapshot path.
// The publisher copies the live screen before returning and takes no ownership
// of the source. It returns false when display shutdown cancels the handoff.
func (i *CoreIO) FramePublisher() func(*types.Screen) bool {
	if i.reusableFrames == nil {
		return nil
	}
	return i.publishFrame
}

func (i *CoreIO) publishFrame(source *types.Screen) bool {
	var frame *types.Screen
	select {
	case <-i.stopping:
		return false
	case frame = <-i.availableFrame:
	}

	*frame = *source
	select {
	case <-i.stopping:
		i.availableFrame <- frame
		return false
	case i.reusableFrames <- frame:
		// Run now owns the buffer and returns it after drawing.
		return true
	}
}

// RequestStop unblocks frame publication even while the display is drawing.
func (i *CoreIO) RequestStop() {
	i.stopOnce.Do(func() { close(i.stopping) })
}

// GetKeyHandler returns the key handler component
// for managing interactions with the keyboard
func (i *CoreIO) GetKeyHandler() *KeyHandler {
	return i.KeyHandler
}

func (i *CoreIO) GetAvgFrameRate() float32 {
	return i.frameRateCounter.Avg()
}

// Run runs the IO event loop
func (i *CoreIO) Run() {
	fpsLock := time.Second / time.Duration(i.frameRateLock)
	fpsThrottler := time.NewTicker(fpsLock)
	defer fpsThrottler.Stop()
	i.run(fpsThrottler.C)
}

func (i *CoreIO) run(ready <-chan time.Time) {
	frameRateCountTicker := time.NewTicker(time.Second)
	defer frameRateCountTicker.Stop()
	frameCount := 0
	defer func() {
		i.RequestStop()
		i.display.Stop()
		i.OnCloseHandler()
	}()

	for {
		select {
		case data := <-i.screenOutputChannel:
			if !i.drawFrame(data, ready) {
				return
			}
			frameCount++
		case frame := <-i.reusableFrames:
			drawn := i.drawFrame(frame, ready)
			i.availableFrame <- frame
			if !drawn {
				return
			}
			frameCount++
		case <-i.stopping:
			return
		case <-i.StopChannel:
			return
		case <-frameRateCountTicker.C:
			i.frameRateCounter.Add(frameCount)
			i.frameRateReporter(i.frameRateCounter.Avg())
			frameCount = 0
		}
	}
}

func (i *CoreIO) drawFrame(frame *types.Screen, ready <-chan time.Time) bool {
	select {
	case <-i.stopping:
		return false
	case <-i.StopChannel:
		return false
	case <-ready:
		i.display.DrawFrame(frame)
		return true
	}
}
