//go:build wasm

package main

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"strings"
	"syscall/js"
	"time"

	"github.com/djhworld/gomeboycolor-wasm/webworker"
	"github.com/djhworld/gomeboycolor/apu"
	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/config"
	"github.com/djhworld/gomeboycolor/gbc"
	"github.com/djhworld/gomeboycolor/saves"
)

const TITLE string = "gomeboycolor"

var BUILD_DATE string

func main() {
	runEmulator()
	// The page terminates the worker after handling the result. Keep Go alive
	// while IndexedDB commits so queued runtime timers can still run.
	select {}
}

func runEmulator() {
	fmt.Printf("%s\n", TITLE)
	fmt.Printf("Built on: %s\n", BUILD_DATE)
	fmt.Println("Copyright (c) 2013-2018. Daniel James Harper.")
	fmt.Println("http://djhworld.github.io/gomeboycolor")
	fmt.Println(strings.Repeat("*", 120))

	var emulatorSetup EmulatorSetup
	start, removeSetupListener := listenForSetup(&emulatorSetup)
	snapshot := <-start

	ioHandler := NewWebIO(
		emulatorSetup.config.FrameRateLock,
		emulatorSetup.config.Headless,
		emulatorSetup.config.DisplayFPS,
	)
	emulator, err := gbc.Init(
		emulatorSetup.cart,
		emulatorSetup.saveStore,
		emulatorSetup.config,
		ioHandler,
	)

	if err != nil {
		removeSetupListener()
		webworker.SendStartFailed(err)
		return
	}
	restored := false
	for emulatorSetup.resume && !snapshot.IsNull() {
		if err := loadSnapshot(emulator, snapshot); err != nil {
			webworker.SendRestoreFailed(err)
			snapshot = <-start
			continue
		}
		ioHandler.KeyHandler.ReleaseAll()
		restored = true
		break
	}
	removeSetupListener()

	fps := emulatorSetup.config.FrameRateLock
	if emulatorSetup.sound {
		// Scale playback by the same ratio as the emulated frame rate.
		playbackRate := float64(fps) * gbc.FRAME_CYCLES / apu.ClockRate
		webworker.SendAudioFormat(apu.SampleRate, playbackRate)
		emulator.SetAudioOutput(webworker.SendAudio)
	}

	// Pace emulation even when the LCD is off and no frames reach CoreIO.
	frameInterval := time.Second / time.Duration(fps)
	nextFrame := time.Now()
	runDone := make(chan struct{})
	go func() {
		defer close(runDone)
		emulator.Run(func(doFrame func()) {
			time.Sleep(time.Until(nextFrame))
			now := time.Now()
			if now.Sub(nextFrame) >= frameInterval {
				nextFrame = now
			}
			nextFrame = nextFrame.Add(frameInterval)
			doFrame()
		})
	}()

	webworker.SendStartOK(restored)
	emulator.RunIO()
	<-runDone

	if emulatorSetup.resume {
		saveSnapshot(emulator)
		return
	}
	webworker.SendStopOK()
}

func loadSnapshot(emulator *gbc.GomeboyColor, snapshot js.Value) error {
	data := make([]byte, snapshot.Get("byteLength").Int())
	js.CopyBytesToGo(data, snapshot)
	compressed, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return err
	}
	defer compressed.Close()
	return emulator.LoadState(compressed)
}

func saveSnapshot(emulator *gbc.GomeboyColor) {
	var data bytes.Buffer
	compressed := gzip.NewWriter(&data)
	if err := errors.Join(emulator.SaveState(compressed), compressed.Close()); err != nil {
		webworker.SendSnapshotFailed(err)
		return
	}
	webworker.SendSnapshot(data.Bytes())
}

func listenForSetup(emulatorSetup *EmulatorSetup) (<-chan js.Value, func()) {
	start := make(chan js.Value, 1)

	messageCB := js.FuncOf(func(_ js.Value, args []js.Value) any {
		input := args[0].Get("data")
		switch input.Index(0).String() {
		case "init":
			if err := emulatorSetup.handleInit(input.Index(1)); err != nil {
				webworker.SendInitFailed(err)
			} else {
				romHash := ""
				if emulatorSetup.resume {
					romHash = emulatorSetup.cart.ROMHash()
				}
				webworker.SendInitOK(romHash)
			}
		case "get-game-id":
			gameId := emulatorSetup.handleGetGameId()
			webworker.SendGotGameId(gameId)
		case "load-save":
			if !emulatorSetup.resume {
				if err := emulatorSetup.handleLoadGame(input.Index(1)); err != nil {
					log.Printf("Could not decode the battery save: %v", err)
				}
			}
			webworker.SendLoadSaveOK()
		case "start":
			start <- input.Index(1)
		}
		return nil
	})

	js.Global().Get("self").Call("addEventListener", "message", messageCB, false)

	webworker.SendLaunchOK()
	return start, func() {
		log.Println("Removing temporary message event handler")
		js.Global().Get("self").Call("removeEventListener", "message", messageCB, false)
		messageCB.Release()
	}
}

type EmulatorSetup struct {
	saveStore saves.Store
	cart      *cartridge.Cartridge
	config    *config.Config
	sound     bool
	resume    bool
}

func (e *EmulatorSetup) handleInit(initData js.Value) error {
	log.Println("Initialising")

	initConfig := initData.Get("config")
	sound := initConfig.Get("sound")
	e.config = &config.Config{
		Title:         TITLE,
		ScreenSize:    1,
		SkipBoot:      initConfig.Get("skipBoot").Bool(),
		DisplayFPS:    initConfig.Get("showfps").Bool(),
		ColorMode:     initConfig.Get("colorMode").Bool(),
		Debug:         false,
		BreakOn:       "0x0000",
		DumpState:     false,
		Headless:      initConfig.Get("headless").Bool(),
		FrameRateLock: int64(initConfig.Get("fpsLock").Int()),
	}
	if e.config.FrameRateLock <= 0 {
		return fmt.Errorf("frame rate must be positive")
	}
	e.sound = sound.Type() == js.TypeBoolean && sound.Bool() && !e.config.Headless
	resume := initConfig.Get("resume")
	e.resume = resume.Type() == js.TypeBoolean && resume.Bool()

	romData := initData.Get("romData")
	romName := romData.Get("name").String()
	romBase64 := romData.Get("base64Bytes").String()
	if romBytes, err := base64.StdEncoding.DecodeString(romBase64); err != nil {
		return err
	} else {
		cart, err := cartridge.NewCartridge(romName, romBytes)
		if err != nil {
			return err
		}

		e.cart = cart
	}

	return nil
}

func (e *EmulatorSetup) handleGetGameId() string {
	return e.cart.ID
}

func (e *EmulatorSetup) handleLoadGame(saveData js.Value) error {
	webStore := NewWebStore()
	e.saveStore = webStore

	if saveDataStr := saveData.String(); saveDataStr != "" {
		return webStore.PutSave(e.cart.ID, saveDataStr)
	}

	return nil
}
