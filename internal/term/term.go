//go:build linux || darwin

// Package term provides the small amount of terminal control the game needs.
// It uses termios directly so the project has no third-party dependencies.
package term

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

// Linux and macOS use different ioctl request numbers for the same
// operations. The values below come from the respective system headers.
const (
	linuxTCGETS     = 0x5401
	linuxTCSETS     = 0x5402
	linuxTIOCGWINSZ = 0x5413

	darwinTIOCGETA   = 0x40487413
	darwinTIOCSETA   = 0x80487414
	darwinTIOCGWINSZ = 0x40087468
)

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

// State is a snapshot of terminal settings that can be restored later.
type State struct {
	termios syscall.Termios
}

func ioctl(fd int, request uintptr, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), request, uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

func ioctlRequests() (get, set, winsize uintptr) {
	switch runtime.GOOS {
	case "linux":
		return linuxTCGETS, linuxTCSETS, linuxTIOCGWINSZ
	case "darwin":
		return darwinTIOCGETA, darwinTIOCSETA, darwinTIOCGWINSZ
	default:
		panic("term: unsupported operating system " + runtime.GOOS)
	}
}

func getTermios(fd int) (syscall.Termios, error) {
	get, _, _ := ioctlRequests()
	var t syscall.Termios
	err := ioctl(fd, get, unsafe.Pointer(&t))
	return t, err
}

func setTermios(fd int, t *syscall.Termios) error {
	_, set, _ := ioctlRequests()
	return ioctl(fd, set, unsafe.Pointer(t))
}

// IsTerminal reports whether fd refers to a terminal.
func IsTerminal(fd int) bool {
	_, err := getTermios(fd)
	return err == nil
}

// MakeRaw puts the terminal into raw mode and returns the previous settings.
// Input is delivered byte by byte without echo, signal generation, or
// canonical line buffering; output post-processing is disabled as well.
func MakeRaw(fd int) (*State, error) {
	old, err := getTermios(fd)
	if err != nil {
		return nil, fmt.Errorf("read terminal settings: %w", err)
	}

	raw := old
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Oflag &^= syscall.OPOST
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0

	if err := setTermios(fd, &raw); err != nil {
		return nil, fmt.Errorf("set raw mode: %w", err)
	}
	return &State{termios: old}, nil
}

// Restore applies terminal settings previously returned by MakeRaw.
func Restore(fd int, state *State) error {
	if state == nil {
		return nil
	}
	if err := setTermios(fd, &state.termios); err != nil {
		return fmt.Errorf("restore terminal settings: %w", err)
	}
	return nil
}

// GetSize returns the terminal's width and height in character cells.
func GetSize(fd int) (width, height int, err error) {
	_, _, winsizeRequest := ioctlRequests()
	var ws winsize
	if err := ioctl(fd, winsizeRequest, unsafe.Pointer(&ws)); err != nil {
		return 0, 0, err
	}
	return int(ws.Col), int(ws.Row), nil
}
