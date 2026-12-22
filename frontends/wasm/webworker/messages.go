//go:build wasm
// +build wasm

package webworker

import (
	"encoding/binary"
	"fmt"
	"syscall/js"
)

func SendLaunchOK() {
	postMessage("launch-ok", "")
}

func SendInitOK(romHash, gameID string) {
	postMessage("init-ok", map[string]any{
		"romHash":          romHash,
		"gameID":           gameID,
		"supportsLiveSave": true,
	})
}

func SendInitFailed(err error) {
	postMessage("init-failed", fmt.Sprintf("Error initialising the emulator: %v", err))
}

func SendStartOK(restored bool) {
	postMessage("start-ok", restored)
}

func SendStartFailed(err error) {
	postMessage("start-failed", err.Error())
}

func SendRestoreFailed(err error) {
	postMessage("restore-failed", err.Error())
}

func SendReloadResult(err error) {
	if err != nil {
		postMessage("reload-result", err.Error())
		return
	}
	postMessage("reload-result", nil)
}

func SendSnapshot(snapshot []byte, colorHardware bool) {
	postBytes("snapshot", "Uint8Array", snapshot, colorHardware)
}

func SendSnapshotFailed(err error) {
	postMessage("snapshot-failed", err.Error())
}

func SendScreenUpdate(screenData []uint8) {
	postBytes("screen-update", "Uint8ClampedArray", screenData)
}

func SendAudioFormat(sampleRate int, playbackRate float64) {
	postMessage("audio-format", []interface{}{sampleRate, playbackRate})
}

func SendAudio(samples []int16) {
	data := make([]byte, len(samples)*2)
	for i, sample := range samples {
		binary.LittleEndian.PutUint16(data[i*2:], uint16(sample))
	}
	// Use a timestamp comparable across the worker and the page.
	performance := js.Global().Get("performance")
	capturedAt := performance.Get("timeOrigin").Float() + performance.Call("now").Float()
	postBytes("audio-update", "Uint8Array", data, capturedAt)
}

func postBytes(action, arrayType string, data []byte, metadata ...any) {
	buffer := js.Global().Get("ArrayBuffer").New(len(data))
	js.CopyBytesToJS(js.Global().Get("Uint8Array").New(buffer), data)
	view := js.Global().Get(arrayType).New(buffer)
	message := append([]any{action, view}, metadata...)
	js.Global().Call("postMessage", message, []any{buffer})
}

func SendFrameRate(rate float32) {
	postMessage("frame-rate-report", rate)
}

func postMessage(action string, body interface{}) {
	js.Global().Call("postMessage", []interface{}{action, body})
}
