package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"strings"

	"github.com/djhworld/gomeboycolor/apu"
	"github.com/djhworld/gomeboycolor/cartridge"
	"github.com/djhworld/gomeboycolor/config"
	"github.com/djhworld/gomeboycolor/gbc"
	"github.com/djhworld/gomeboycolor/saves"
	"gopkg.in/urfave/cli.v1"
)

const TITLE string = "gomeboycolor"

var VERSION string = "0.0.1"

func init() {
	// GLFW initialization and event handling must run on the main OS thread.
	runtime.LockOSThread()
}

func main() {
	app := cli.NewApp()
	app.Name = "gomeboycolor"
	app.Usage = "Gameboy Color emulator"
	app.ArgsUsage = "<path-to-ROM>"
	app.Version = VERSION
	app.UsageText = "gomeboycolor [flags] <path-to-ROM-file>"
	app.Action = run

	app.Flags = []cli.Flag{
		cli.StringFlag{
			Name:  "title",
			Value: TITLE,
			Usage: "Title to use",
		},
		cli.BoolFlag{
			Name:  "showfps",
			Usage: "Calculate and display frames per second",
		},
		cli.BoolFlag{
			Name:  "skipboot",
			Usage: "Skip boot sequence",
		},
		cli.BoolFlag{
			Name:  "no-color",
			Usage: "Disable Gameboy Color Hardware",
		},
		cli.BoolFlag{
			Name:  "headless",
			Usage: "Run emulator without output",
		},
		cli.BoolFlag{
			Name:  "resume",
			Usage: "Load and save the full emulator state instead of battery saves",
		},
		cli.Int64Flag{
			Name:  "fpslock",
			Value: 59,
			Usage: "Lock framerate to this. Going higher than default might be unstable!",
		},
		cli.IntFlag{
			Name:  "size",
			Value: 1,
			Usage: "Screen size multiplier",
		},
		cli.BoolFlag{
			Name:  "debug",
			Usage: "Enable debugger",
		},
		cli.BoolFlag{
			Name:  "dump",
			Usage: "Print state of machine after each cycle (WARNING - WILL RUN SLOW)",
		},
		cli.StringFlag{
			Name:  "b",
			Value: "0x0000",
			Usage: "Break into debugger when PC equals a given value between 0x0000 and 0xFFFF",
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}

func run(c *cli.Context) error {
	runtime.GOMAXPROCS(runtime.NumCPU())
	fmt.Printf("%s. %s\n", TITLE, VERSION)
	fmt.Println("Copyright (c) 2018. Daniel James Harper.")
	fmt.Println("http://djhworld.github.io/gomeboycolor")
	fmt.Println(strings.Repeat("*", 120))

	if c.NArg() != 1 {
		return errors.New("Please specify the location of a ROM to boot")
	}

	var colorMode bool = true
	if c.Bool("no-color") {
		colorMode = false
	}

	//Parse and validate settings file (if found)
	conf := &config.Config{
		Title:         TITLE,
		ScreenSize:    c.Int("size"),
		SkipBoot:      c.Bool("skipboot"),
		DisplayFPS:    c.Bool("showfps"),
		ColorMode:     colorMode,
		Debug:         c.Bool("debug"),
		BreakOn:       c.String("b"),
		DumpState:     c.Bool("dump"),
		Headless:      c.Bool("headless"),
		FrameRateLock: c.Int64("fpslock"),
	}
	fmt.Println(conf)

	cart, err := createCartridge(c.Args().Get(0))
	if err != nil {
		return err
	}

	log.Println("Starting emulator")

	store, err := saves.NewFileStore()
	if err != nil {
		return err
	}
	resume := c.Bool("resume")
	var batteryStore saves.Store
	if !resume {
		batteryStore = store
	}
	ioHandler := NewGlfwIO(conf.FrameRateLock, conf.Headless, conf.DisplayFPS)
	emulator, err := gbc.Init(cart, batteryStore, conf, ioHandler)
	if err != nil {
		return err
	}

	if resume {
		err := store.LoadState(cart.ROMHash(), emulator.LoadState)
		switch {
		case err == nil:
			ioHandler.KeyHandler.ReleaseAll()
			log.Println("Resumed emulator state")
		case errors.Is(err, os.ErrNotExist):
			log.Println("No emulator state found. Booting normally.")
		default:
			ioHandler.RequestStop()
			emulator.RunIO()
			return fmt.Errorf("load emulator state: %w", err)
		}

		signals, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		stop := context.AfterFunc(signals, ioHandler.RequestStop)
		defer stop()
	}

	if !conf.Headless {
		// Match playback to the emulator's configured video speed.
		nativeFrameRate := float64(apu.ClockRate) / gbc.FRAME_CYCLES
		playbackRate := apu.SampleRate * (float64(conf.FrameRateLock) / nativeFrameRate)
		audio, err := openAudio(playbackRate)
		if err != nil {
			log.Printf("Audio unavailable: %v", err)
		} else if audio != nil {
			defer audio.close()
			emulator.SetAudioOutput(audio.write)
		}
	}

	emulationDone := make(chan struct{})
	go func() {
		defer close(emulationDone)
		emulator.Run(func(doFrame func()) { doFrame() })
	}()
	emulator.RunIO()
	<-emulationDone

	if resume {
		if err := store.SaveState(cart.ROMHash(), emulator.SaveState); err != nil {
			return fmt.Errorf("save emulator state: %w", err)
		}
		log.Println("Saved emulator state")
	}

	log.Println("Goodbye!")
	return nil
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

	var size int64 = stats.Size()
	bytes := make([]byte, size)

	bufr := bufio.NewReader(file)
	_, err = bufr.Read(bytes)

	return bytes, err
}
