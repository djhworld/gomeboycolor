//go:build !darwin
// +build !darwin

package main

type audioOutput struct{}

func openAudio(float64) (*audioOutput, error) { return nil, nil }
func (*audioOutput) write([]int16)            {}
func (*audioOutput) close()                   {}
