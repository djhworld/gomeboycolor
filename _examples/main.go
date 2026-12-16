package main

import (
	"bufio"
	"errors"
	"flag"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/djhworld/gomeboycolor/apu"
	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/config"
	"github.com/djhworld/gomeboycolor/gbc"
)

func main() {
	runtime.GOMAXPROCS(runtime.NumCPU())

	noSound := flag.Bool("nosound", false, "disable emulator audio")
	flag.Parse()
	if flag.NArg() != 1 {
		log.Fatalf("ERROR: %v", errors.New("Please specify the location of a ROM to boot"))
	}
	if err := run(flag.Arg(0), !*noSound); err != nil {
		log.Fatal(err)
	}
}

func run(romFile string, sound bool) (runErr error) {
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

	emulator, err := gbc.Init(cart, store, conf, ioHandler)
	if err != nil {
		return err
	}
	if audio != nil {
		emulator.SetAudioOutput(audio.writeSamples)
	}

	ioDone := make(chan struct{})
	emulationDone := make(chan struct{})
	go func() {
		defer close(emulationDone)
		emulator.Run(func(frame func()) {
			runFrame(func() {
				quit := ioHandler.updateButtons(time.Now())
				select {
				case <-audioDone:
					quit = true
				default:
				}
				if quit {
					// Let the I/O loop save cartridge RAM between frames.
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
	romContents, err := retrieveROM(romFilename)
	if err != nil {
		return nil, err
	}

	return cartridge.NewCartridge(romFilename, romContents)
}

func retrieveROM(filename string) ([]byte, error) {
	file, err := os.Open(filename)

	if err != nil {
		return nil, err
	}
	defer file.Close()

	stats, statsErr := file.Stat()
	if statsErr != nil {
		return nil, statsErr
	}

	size := stats.Size()
	bytes := make([]byte, size)

	bufr := bufio.NewReader(file)
	_, err = bufr.Read(bytes)

	return bytes, err
}
