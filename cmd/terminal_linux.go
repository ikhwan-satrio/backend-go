//go:build linux

package cmd

import (
	"syscall"
	"unsafe"
)

type terminalState struct {
	original syscall.Termios
}

func isTerminal(fd uintptr) bool {
	var termios syscall.Termios
	_, _, errno := syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&termios)),
		0, 0, 0,
	)
	return errno == 0
}

func makeRaw(fd uintptr) (*terminalState, error) {
	var original syscall.Termios
	_, _, errno := syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TCGETS),
		uintptr(unsafe.Pointer(&original)),
		0, 0, 0,
	)
	if errno != 0 {
		return nil, errno
	}

	raw := original
	raw.Iflag &^= syscall.BRKINT | syscall.ICRNL | syscall.INPCK | syscall.ISTRIP | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Cflag |= syscall.CS8
	raw.Lflag &^= syscall.ECHO | syscall.ICANON | syscall.IEXTEN | syscall.ISIG
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0

	_, _, errno = syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&raw)),
		0, 0, 0,
	)
	if errno != 0 {
		return nil, errno
	}
	return &terminalState{original: original}, nil
}

func restoreTerminal(fd uintptr, state *terminalState) error {
	if state == nil {
		return nil
	}
	_, _, errno := syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TCSETS),
		uintptr(unsafe.Pointer(&state.original)),
		0, 0, 0,
	)
	if errno != 0 {
		return errno
	}
	return nil
}

func terminalSize(fd uintptr) (int, int) {
	type winsize struct {
		Row    uint16
		Col    uint16
		Xpixel uint16
		Ypixel uint16
	}
	var size winsize
	_, _, errno := syscall.Syscall6(
		syscall.SYS_IOCTL,
		fd,
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(&size)),
		0, 0, 0,
	)
	if errno != 0 || size.Col == 0 || size.Row == 0 {
		return 0, 0
	}
	return int(size.Col), int(size.Row)
}
