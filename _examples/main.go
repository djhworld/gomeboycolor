package main

import (
	"bytes"
	"compress/gzip"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/djhworld/gomeboycolor/apu"
	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/config"
	"github.com/djhworld/gomeboycolor/gbc"
	"github.com/djhworld/gomeboycolor/saves"
)

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	noSound := flag.Bool("nosound", false, "disable emulator audio")
	resume := flag.Bool("resume", false, "load and save the full emulator state instead of battery saves")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatalf("ERROR: %v", errors.New("Please specify the location of a ROM to boot"))
	}
	if err := run(flag.Arg(0), !*noSound, *resume); err != nil {
		log.Fatal(err)
	}
}

func run(romFile string, sound, resume bool) (runErr error) {
	// 1. Setup configuration
	conf := &config.Config{
		Title:         "dummmy gomeboycolor",
		ScreenSize:    1,
		SkipBoot:      false,
		DisplayFPS:    true,
		ColorMode:     true,
		Debug:         false,
		BreakOn:       "0x0000",
		DumpState:     false,
		Headless:      false,
		FrameRateLock: 58,
	}

	cart, err := createCartridge(romFile)
	if err != nil {
		return err
	}
	store, err := newFileStore()
	if err != nil {
		return err
	}

	runFrame := func(frame func()) { frame() }
	if sound {
		// Pace emulation at the APU's clock rate. Keep the display's frame
		// limiter above that rate so it doesn't starve the audio stream.
		conf.FrameRateLock = 120
		runFrame = pacedFrameRunner()
	}

	ioHandler := NewTerminalIO(conf.FrameRateLock, conf.Headless, conf.DisplayFPS)
	var audio *terminalAudio
	var audioDone <-chan struct{}
	if sound {
		audio, err = startTerminalAudio()
		if err != nil {
			return err
		}
		audioDone = audio.done
		defer func() { runErr = errors.Join(runErr, audio.close()) }()
	}

	var batteryStore saves.Store
	if !resume {
		batteryStore = store
	}
	emulator, err := gbc.Init(cart, batteryStore, conf, ioHandler)
	if err != nil {
		return err
	}
	if audio != nil {
		emulator.SetAudioOutput(audio.writeSamples)
	}
	if resume {
		err := loadStateFromDisk(emulator, store, cart.ROMHash())
		switch {
		case err == nil:
			ioHandler.KeyHandler.ReleaseAll()
		case errors.Is(err, os.ErrNotExist):
			log.Println("No compressed emulator state found. Booting normally.")
		default:
			return fmt.Errorf("load emulator state: %w", err)
		}
	}
	if err := ioHandler.openScreen(); err != nil {
		return fmt.Errorf("open terminal screen: %w", err)
	}

	ioDone := make(chan struct{})
	emulationDone := make(chan struct{})
	skipSnapshot := false
	go func() {
		defer close(emulationDone)
		emulator.Run(func(frame func()) {
			runFrame(func() {
				action := ioHandler.updateButtons(time.Now())
				quit := action != continueEmulation
				select {
				case <-audioDone:
					quit = true
				default:
				}
				if quit {
					skipSnapshot = action == quitWithoutSnapshot
					// Stop between frames so shutdown can persist a consistent state.
					ioHandler.StopChannel <- 1
					<-ioDone
					return
				}
				frame()
			})
		})
	}()
	emulator.RunIO()
	close(ioDone)
	<-emulationDone
	if resume && !skipSnapshot {
		if err := saveStateToDisk(emulator, store, cart.ROMHash()); err != nil {
			return fmt.Errorf("save emulator state: %w", err)
		}
	}
	return nil
}

func pacedFrameRunner() func(func()) {
	const frameDuration = time.Second * gbc.FRAME_CYCLES / apu.ClockRate
	var nextFrame time.Time
	return func(frame func()) {
		now := time.Now()
		if nextFrame.Before(now.Add(-frameDuration)) {
			nextFrame = now
		}
		time.Sleep(time.Until(nextFrame))
		frame()
		nextFrame = nextFrame.Add(frameDuration)
	}
}

func createCartridge(romFilename string) (*cartridge.Cartridge, error) {
	romContents, err := os.ReadFile(romFilename)
	if err != nil {
		return nil, err
	}

	return cartridge.NewCartridge(romFilename, romContents)
}

func saveStateToDisk(emulator *gbc.GomeboyColor, store *fileStore, romHash string) error {
	var data bytes.Buffer
	compressed := gzip.NewWriter(&data)
	encodeErr := emulator.SaveState(compressed)
	if err := errors.Join(encodeErr, compressed.Close()); err != nil {
		return err
	}
	file, err := store.createState(romHash)
	if err != nil {
		return err
	}
	_, writeErr := data.WriteTo(file)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	log.Printf("Flushed emulator state to %q", file.destination)
	return nil
}

func loadStateFromDisk(emulator *gbc.GomeboyColor, store *fileStore, romHash string) error {
	file, err := store.openState(romHash)
	if err != nil {
		return err
	}
	defer file.Close()
	compressed, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer compressed.Close()
	if err := emulator.LoadState(compressed); err != nil {
		return err
	}
	log.Printf("Reloaded emulator state from %q", file.Name())
	return nil
}
