//go:build wasm
// +build wasm

package main

import (
	"log"

	"syscall/js"

	"github.com/djhworld/gomeboycolor-wasm/webworker"
	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/djhworld/gomeboycolor/types"
)

const (
	JsKeyUp    = 38
	JsKeyDown  = 40
	JsKeyLeft  = 37
	JsKeyRight = 39
	JsKeyZ     = 90
	JsKeyX     = 88
	JsKeyA     = 65
	JsKeyS     = 83
	ALPHA_FULL = 255
	FOUR       = 4
)

var DefaultControlScheme inputoutput.ControlScheme = inputoutput.ControlScheme{
	UP:     JsKeyUp,
	DOWN:   JsKeyDown,
	LEFT:   JsKeyLeft,
	RIGHT:  JsKeyRight,
	A:      JsKeyZ,
	B:      JsKeyX,
	START:  JsKeyA,
	SELECT: JsKeyS,
}

// WebIO is for running the emulator in a web environment
type WebIO struct {
	*inputoutput.CoreIO
	html5Display   *html5CanvasDisplay
	saveRequests   chan struct{}
	reloadRequests chan js.Value
}

func NewWebIO(frameRateLock int64, headless bool, displayFps bool) *WebIO {
	log.Println("Creating Web based IO Handler")
	html5Display := new(html5CanvasDisplay)

	frameRateReporter := func(v float32) {
		if displayFps {
			log.Printf("Average frame rate\t%.2f\tfps", v)
			webworker.SendFrameRate(v)
		}
	}

	core := inputoutput.NewCoreIO(frameRateLock, headless, frameRateReporter, html5Display)
	core.EnableFrameReuse()
	return &WebIO{
		CoreIO:         core,
		html5Display:   html5Display,
		saveRequests:   make(chan struct{}, 1),
		reloadRequests: make(chan js.Value, 1),
	}
}

func (i *WebIO) Init(title string, screenSize int, onCloseHandler func()) error {
	var err error = nil
	i.OnCloseHandler = onCloseHandler

	self := js.Global().Get("self")
	var messageCB js.Func
	messageCB = js.FuncOf(func(_ js.Value, args []js.Value) any {
		input := args[0].Get("data")
		switch input.Index(0).String() {
		case "ku":
			i.KeyHandler.KeyUp(input.Index(1).Int())
		case "kd":
			i.KeyHandler.KeyDown(input.Index(1).Int())
		case "save":
			select {
			case i.saveRequests <- struct{}{}:
			default:
			}
		case "reload":
			select {
			case i.reloadRequests <- input.Index(1):
			default:
			}
		case "stop":
			self.Call("removeEventListener", "message", messageCB, false)
			messageCB.Release()
			i.RequestStop()
		}
		return nil
	})

	err = i.html5Display.init(title, i.Headless)
	if err != nil {
		return err
	}

	i.KeyHandler.Init(DefaultControlScheme) //TODO: allow user to define controlscheme

	self.Call("addEventListener", "message", messageCB, false)

	return err
}

type html5CanvasDisplay struct {
	Name      string
	imageData []uint8
	headless  bool
}

func (s *html5CanvasDisplay) init(title string, headless bool) error {
	s.Name = inputoutput.PREFIX + "-SCREEN"
	log.Printf("%s: Initialising display", s.Name)

	imageDataLen := inputoutput.SCREEN_WIDTH * inputoutput.SCREEN_HEIGHT * 4
	s.imageData = make([]uint8, imageDataLen, imageDataLen)
	s.headless = headless

	return nil
}

func (s *html5CanvasDisplay) Stop() {
	// noop
}

func (s *html5CanvasDisplay) DrawFrame(screenData *types.Screen) {
	i := 0

	for y := 0; y < inputoutput.SCREEN_HEIGHT; y++ {
		for x := 0; x < inputoutput.SCREEN_WIDTH; x++ {
			var pixel types.RGB = screenData[y][x]
			s.imageData[i] = pixel.Red
			s.imageData[i+1] = pixel.Green
			s.imageData[i+2] = pixel.Blue
			s.imageData[i+3] = ALPHA_FULL
			i += FOUR
		}
	}

	if !s.headless {
		webworker.SendScreenUpdate(s.imageData)
	}
}
