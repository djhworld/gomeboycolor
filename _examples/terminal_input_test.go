package main

import (
	"testing"
	"time"

	"github.com/djhworld/gomeboycolor/inputoutput"
	"github.com/gdamore/tcell/v3"
)

type joypadInterrupts int

func (n *joypadInterrupts) RequestInterrupt(byte) { (*n)++ }

func testTerminalInput(reportsRelease bool) (*TerminalIO, chan tcell.Event, *joypadInterrupts) {
	terminal := NewTerminalIO(60, false, false)
	events := make(chan tcell.Event, 8)
	interrupts := new(joypadInterrupts)
	terminal.KeyHandler.Init(DummyControlScheme)
	terminal.KeyHandler.LinkIRQHandler(interrupts)
	terminal.keyEvents = events
	terminal.reportsRelease = reportsRelease
	terminal.heldButtons = make(map[int]terminalButton)
	return terminal, events, interrupts
}

func assertJoypad(t *testing.T, terminal *TerminalIO, directions, buttons byte) {
	t.Helper()
	keys := terminal.KeyHandler
	keys.Write(0xff00, inputoutput.ROW_2)
	gotDirections := keys.Read(0xff00)
	keys.Write(0xff00, inputoutput.ROW_1)
	gotButtons := keys.Read(0xff00)
	if gotDirections != directions || gotButtons != buttons {
		t.Fatalf("joypad directions/buttons = %04b/%04b, want %04b/%04b", gotDirections, gotButtons, directions, buttons)
	}
}

func TestTerminalHoldsButtonsUntilRelease(t *testing.T) {
	terminal, events, interrupts := testTerminalInput(true)
	now := time.Now()
	events <- tcell.NewEventKeyEx(tcell.KeyRight, "", tcell.ModNone, true, tcell.KeyRight, 1)
	events <- tcell.NewEventKeyEx(tcell.KeyRune, "z", tcell.ModNone, true, tcell.KeyZ, 1)
	terminal.updateButtons(now)
	assertJoypad(t, terminal, 0xe, 0xe)

	events <- tcell.NewEventKeyEx(tcell.KeyRight, "", tcell.ModNone, true, tcell.KeyRight, 2)
	terminal.updateButtons(now.Add(time.Second))
	assertJoypad(t, terminal, 0xe, 0xe)
	if *interrupts != 2 {
		t.Fatalf("joypad interrupts = %d, want one for each new press", *interrupts)
	}

	events <- tcell.NewEventKeyEx(tcell.KeyRight, "", tcell.ModNone, false, tcell.KeyRight, 1)
	terminal.updateButtons(now.Add(2 * time.Second))
	assertJoypad(t, terminal, 0xf, 0xe)

	events <- tcell.NewEventFocus(false)
	terminal.updateButtons(now.Add(3 * time.Second))
	assertJoypad(t, terminal, 0xf, 0xf)
}

func TestTerminalKeepsFastTapForOneFrame(t *testing.T) {
	terminal, events, _ := testTerminalInput(true)
	now := time.Now()
	events <- tcell.NewEventKeyEx(tcell.KeyRune, "z", tcell.ModNone, true, tcell.KeyZ, 1)
	events <- tcell.NewEventKeyEx(tcell.KeyRune, "z", tcell.ModNone, false, tcell.KeyZ, 1)
	terminal.updateButtons(now)
	assertJoypad(t, terminal, 0xf, 0xe)

	terminal.updateButtons(now.Add(time.Second / 60))
	assertJoypad(t, terminal, 0xf, 0xf)
}

func TestTerminalUsesRepeatTimeoutWithoutReleaseEvents(t *testing.T) {
	terminal, events, interrupts := testTerminalInput(false)
	now := time.Now()
	events <- tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)
	events <- tcell.NewEventKey(tcell.KeyRune, "x", tcell.ModNone)
	terminal.updateButtons(now)
	assertJoypad(t, terminal, 0xe, 0xd)

	events <- tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)
	terminal.updateButtons(now.Add(keyRepeatTimeout / 2))
	terminal.updateButtons(now.Add(keyRepeatTimeout))
	assertJoypad(t, terminal, 0xe, 0xf)

	terminal.updateButtons(now.Add(2 * keyRepeatTimeout))
	assertJoypad(t, terminal, 0xf, 0xf)
	if *interrupts != 2 {
		t.Fatalf("joypad interrupts = %d, want one for each new press", *interrupts)
	}
}

func TestTerminalQuitKeys(t *testing.T) {
	terminal, events, _ := testTerminalInput(true)
	now := time.Now()
	for _, tc := range []struct {
		event *tcell.EventKey
		want  terminalAction
	}{
		{tcell.NewEventKeyEx(tcell.KeyRune, "q", tcell.ModNone, false, tcell.KeyQ, 1), continueEmulation},
		{tcell.NewEventKey(tcell.KeyRune, "q", tcell.ModNone), quitWithoutSnapshot},
		{tcell.NewEventKey(tcell.KeyRune, "Q", tcell.ModShift), quitWithoutSnapshot},
		{tcell.NewEventKey(tcell.KeyEscape, "", tcell.ModNone), quitNormally},
	} {
		events <- tc.event
		if got := terminal.updateButtons(now); got != tc.want {
			t.Errorf("%s returned %v, want %v", tc.event.Name(), got, tc.want)
		}
	}
}
