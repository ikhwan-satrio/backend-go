//go:build !linux

package cmd

import "errors"

type terminalState struct{}

func isTerminal(uintptr) bool {
	return false
}

func makeRaw(uintptr) (*terminalState, error) {
	return nil, errors.New("tui is not supported on this platform")
}

func restoreTerminal(uintptr, *terminalState) error {
	return nil
}

func terminalSize(uintptr) (int, int) {
	return 0, 0
}
