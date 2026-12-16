package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"

	"github.com/djhworld/gomeboycolor/apu"
)

type terminalAudio struct {
	input  io.WriteCloser
	pcm    []byte
	cancel context.CancelFunc
	done   chan struct{}
	err    error
}

func startTerminalAudio(stop chan<- int) (*terminalAudio, error) {
	ctx, cancel := context.WithCancel(context.Background())
	player := exec.CommandContext(ctx, "ffplay", "-nodisp", "-autoexit", "-loglevel", "error",
		"-f", "s16le", "-sample_rate", strconv.Itoa(apu.SampleRate), "-ch_layout", "stereo",
		"-probesize", "32", "-analyzeduration", "1", "-i", "pipe:0")
	var stderr bytes.Buffer
	player.Stderr = &stderr
	input, err := player.StdinPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	if err := player.Start(); err != nil {
		cancel()
		input.Close()
		return nil, fmt.Errorf("start ffplay: %w", err)
	}

	audio := &terminalAudio{input: input, cancel: cancel, done: make(chan struct{})}
	go func() {
		defer close(audio.done)
		err := player.Wait()
		if ctx.Err() != nil {
			return
		}
		if message := strings.TrimSpace(stderr.String()); message != "" {
			audio.err = fmt.Errorf("ffplay: %s", message)
		} else if err != nil {
			audio.err = fmt.Errorf("ffplay: %w", err)
		} else {
			audio.err = fmt.Errorf("ffplay stopped unexpectedly")
		}
		select {
		case stop <- 1:
		default:
		}
	}()
	return audio, nil
}

func (a *terminalAudio) writeSamples(samples []int16) {
	a.pcm = a.pcm[:0]
	for _, sample := range samples {
		a.pcm = binary.LittleEndian.AppendUint16(a.pcm, uint16(sample))
	}
	// The pipe provides backpressure if playback falls behind. If ffplay exits,
	// the waiting goroutine reports the error and stops the terminal loop.
	_, _ = a.input.Write(a.pcm)
}

func (a *terminalAudio) close() error {
	a.cancel()
	a.input.Close()
	<-a.done
	return a.err
}
