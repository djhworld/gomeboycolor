package main

import (
	"log"
	"strings"
	"time"

	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/djhworld/gomeboycolor/types"
	"github.com/gdamore/tcell/v3"
)

// Setup the gameboy controls -> key code mappings
var DummyControlScheme inputoutput.ControlScheme = inputoutput.ControlScheme{
	UP:     int(tcell.KeyUp),
	DOWN:   int(tcell.KeyDown),
	LEFT:   int(tcell.KeyLeft),
	RIGHT:  int(tcell.KeyRight),
	A:      'z',
	B:      'x',
	START:  'a',
	SELECT: 's',
}

// Terminals that only send presses use auto-repeat to keep a button held.
const keyRepeatTimeout = 100 * time.Millisecond

type terminalAction int

const (
	continueEmulation terminalAction = iota
	quitNormally
	quitWithoutSnapshot
)

type terminalButton struct {
	pressedThisFrame bool
	releaseAt        time.Time
}

// TerminalIO is simple IO handler that outputs screen data to a terminal
type TerminalIO struct {
	*inputoutput.CoreIO
	terminalDisplay *terminalDisplay
	keyEvents       <-chan tcell.Event
	reportsRelease  bool
	heldButtons     map[int]terminalButton
}

func NewTerminalIO(frameRateLock int64, headless bool, displayFps bool) *TerminalIO {
	log.Println("Creating TERMINAL based IO Handler")

	frameRateReporter := func(v float32) {
		if displayFps {
			//log.Printf("Average frame rate\t%.2f\tfps", v)
		}
	}

	terminalDisplay := new(terminalDisplay)
	core := inputoutput.NewCoreIO(frameRateLock, headless, frameRateReporter, terminalDisplay)
	core.EnableFrameReuse()

	return &TerminalIO{
		CoreIO:          core,
		terminalDisplay: terminalDisplay,
	}
}

func (i *TerminalIO) Init(title string, screenSize int, onCloseHandler func()) error {
	i.OnCloseHandler = onCloseHandler
	i.KeyHandler.Init(DummyControlScheme)
	return nil
}

// openScreen switches to the game display after startup logging is complete.
func (i *TerminalIO) openScreen() error {
	screen, err := tcell.NewScreen(tcell.OptAdvancedKeys(true))
	if err != nil {
		return err
	}

	if err = screen.Init(); err != nil {
		return err
	}

	screen.Clear()
	screen.EnableFocus()

	err = i.terminalDisplay.init(screen)
	if err != nil {
		return err
	}

	i.keyEvents = screen.EventQ()
	protocol := screen.KeyboardProtocol()
	i.reportsRelease = protocol == tcell.KittyKeyboard || protocol == tcell.Win32Keyboard
	i.heldButtons = make(map[int]terminalButton)

	return nil
}

// Read input on the emulation goroutine so joypad updates and interrupts are
// applied before the CPU runs the next frame.
func (i *TerminalIO) updateButtons(now time.Time) terminalAction {
	for key, button := range i.heldButtons {
		if !button.releaseAt.IsZero() && !now.Before(button.releaseAt) {
			i.KeyHandler.KeyUp(key)
			delete(i.heldButtons, key)
			continue
		}
		button.pressedThisFrame = false
		i.heldButtons[key] = button
	}

	// Process queued input without waiting for more events.
	for range len(i.keyEvents) {
		switch event := (<-i.keyEvents).(type) {
		case *tcell.EventKey:
			if event.Pressed() {
				switch {
				case event.Key() == tcell.KeyEscape:
					return quitNormally
				case event.Key() == tcell.KeyRune && strings.EqualFold(event.Str(), "q"):
					return quitWithoutSnapshot
				}
			}
			i.updateButton(event, now)
		case *tcell.EventFocus:
			if !event.Focused {
				for key := range i.heldButtons {
					i.KeyHandler.KeyUp(key)
				}
				clear(i.heldButtons)
			}
		}
	}
	return continueEmulation
}

func (i *TerminalIO) updateButton(event *tcell.EventKey, now time.Time) {
	key := int(event.Key())
	if event.Key() == tcell.KeyRune {
		character := strings.ToLower(event.Str())
		if len(character) != 1 {
			return
		}
		key = int(character[0])
	}
	switch key {
	case DummyControlScheme.UP, DummyControlScheme.DOWN, DummyControlScheme.LEFT, DummyControlScheme.RIGHT,
		DummyControlScheme.A, DummyControlScheme.B, DummyControlScheme.START, DummyControlScheme.SELECT:
	default:
		return
	}

	button, held := i.heldButtons[key]
	if event.Pressed() {
		if !held {
			i.KeyHandler.KeyDown(key)
			button.pressedThisFrame = true
		}
		button.releaseAt = time.Time{}
		if !i.reportsRelease {
			button.releaseAt = now.Add(keyRepeatTimeout)
		}
		i.heldButtons[key] = button
	} else if held {
		if button.pressedThisFrame {
			// Even a tap received entirely between frames must reach the game.
			button.releaseAt = now
			i.heldButtons[key] = button
		} else {
			i.KeyHandler.KeyUp(key)
			delete(i.heldButtons, key)
		}
	}
}

type terminalDisplay struct {
	screen tcell.Screen
	image  *kittyDisplay
}

func (n *terminalDisplay) init(screen tcell.Screen) error {
	n.screen = screen
	n.image = openKittyDisplay()
	if n.image != nil {
		screen.HideCursor()
		screen.Show()
	}
	return nil
}

func (n *terminalDisplay) Stop() {
	if n.image != nil {
		n.image.close()
	}
	n.screen.Fini()
}

// DrawFrame receives the screen data that you can use to draw to your display
func (n *terminalDisplay) DrawFrame(screenData *types.Screen) {
	if n.image != nil {
		columns, rows := n.screen.Size()
		if columns > 0 && rows > 0 {
			n.image.draw(screenData, columns, rows)
		}
		return
	}
	st := tcell.StyleDefault
	for y := 0; y < inputoutput.SCREEN_HEIGHT; y++ {
		for x := 0; x < inputoutput.SCREEN_WIDTH; x++ {
			var pixel types.RGB = screenData[y][x]
			color := tcell.NewRGBColor(int32(pixel.Red), int32(pixel.Green), int32(pixel.Blue))
			st = st.Background(color)
			n.screen.Put(x, y, " ", st)
		}
	}
	n.screen.Show()
}
