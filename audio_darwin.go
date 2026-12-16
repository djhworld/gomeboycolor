package main

/*
#cgo LDFLAGS: -framework AudioToolbox
#include "audio_darwin.h"
*/
import "C"

import (
	"fmt"
	"sync"
	"unsafe"
)

type audioOutput struct {
	mu     sync.Mutex
	output *C.AudioOutput
}

func openAudio(playbackRate float64) (*audioOutput, error) {
	audio := new(audioOutput)
	if status := C.openAudioQueue(C.double(playbackRate), &audio.output); status != 0 {
		return nil, fmt.Errorf("opening macOS audio output: OSStatus %d", int(status))
	}
	return audio, nil
}

func (a *audioOutput) write(samples []int16) {
	a.mu.Lock()
	defer a.mu.Unlock()

	// The native ring buffer copies the samples before this call returns.
	if a.output != nil && len(samples) != 0 {
		C.writeAudio(a.output, (*C.int16_t)(unsafe.Pointer(&samples[0])), C.size_t(len(samples)))
	}
}

func (a *audioOutput) close() {
	a.mu.Lock()
	output := a.output
	a.output = nil
	a.mu.Unlock()
	// Release the Go lock before AudioQueue waits for its refill callback.
	if output != nil {
		C.closeAudio(output)
	}
}
