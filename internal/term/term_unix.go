//go:build linux || darwin

package term

import (
	"os"
	"syscall"
	"unsafe"
)

type winsize struct {
	rows, cols, xpixel, ypixel uint16
}

func ioctl(fd, req, arg uintptr) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, req, arg)
	if e != 0 {
		return e
	}
	return nil
}

// Size 返回终端可见区域的行列数。
func Size() (int, int) {
	ws := &winsize{}
	if err := ioctl(os.Stdout.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(ws))); err != nil {
		return 100, 30
	}
	if ws.cols == 0 || ws.rows == 0 {
		return 100, 30
	}
	return int(ws.cols), int(ws.rows)
}

// IsTerminal 判断是否为终端。
func IsTerminal(f *os.File) bool {
	var t syscall.Termios
	return ioctl(f.Fd(), ioctlGetTermios, uintptr(unsafe.Pointer(&t))) == nil
}

// MakeRaw 进入 raw 模式，返回恢复函数。
func MakeRaw(f *os.File) (func(), error) {
	var old syscall.Termios
	if err := ioctl(f.Fd(), ioctlGetTermios, uintptr(unsafe.Pointer(&old))); err != nil {
		return func() {}, err
	}
	raw := old
	raw.Iflag &^= syscall.IGNBRK | syscall.BRKINT | syscall.PARMRK | syscall.ISTRIP |
		syscall.INLCR | syscall.IGNCR | syscall.ICRNL | syscall.IXON
	raw.Lflag &^= syscall.ECHO | syscall.ECHONL | syscall.ICANON | syscall.ISIG | syscall.IEXTEN
	raw.Cflag &^= syscall.CSIZE | syscall.PARENB
	raw.Cflag |= syscall.CS8
	raw.Cc[syscall.VMIN] = 1
	raw.Cc[syscall.VTIME] = 0
	if err := ioctl(f.Fd(), ioctlSetTermios, uintptr(unsafe.Pointer(&raw))); err != nil {
		return func() {}, err
	}
	return func() {
		_ = ioctl(f.Fd(), ioctlSetTermios, uintptr(unsafe.Pointer(&old)))
	}, nil
}

// Init 平台相关的初始化（Windows 需要开 VT 模式，Unix 空实现）。
func Init() {}
