//go:build windows

package term

import (
	"os"
	"syscall"
	"unsafe"
)

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode             = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode             = kernel32.NewProc("SetConsoleMode")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
	procSetConsoleOutputCP         = kernel32.NewProc("SetConsoleOutputCP")
)

type coord struct{ x, y int16 }

type smallRect struct {
	left, top, right, bottom int16
}

type consoleScreenBufferInfo struct {
	size              coord
	cursorPosition    coord
	attributes        uint16
	window            smallRect
	maximumWindowSize coord
}

const (
	enableProcessedOutput           = 0x0001
	enableWrapAtEOLOutput           = 0x0002
	enableVirtualTerminalProcessing = 0x0004

	enableProcessedInput        = 0x0001
	enableLineInput             = 0x0002
	enableEchoInput             = 0x0004
	enableWindowInput           = 0x0008
	enableVirtualTerminalInput  = 0x0200
)

func getMode(f *os.File) (uint32, bool) {
	var m uint32
	r, _, _ := procGetConsoleMode.Call(f.Fd(), uintptr(unsafe.Pointer(&m)))
	return m, r != 0
}

func setMode(f *os.File, m uint32) bool {
	r, _, _ := procSetConsoleMode.Call(f.Fd(), uintptr(m))
	return r != 0
}

// IsTerminal 判断是否为控制台。
func IsTerminal(f *os.File) bool {
	_, ok := getMode(f)
	return ok
}

// Init 打开 UTF-8 代码页与虚拟终端序列支持。
func Init() {
	procSetConsoleOutputCP.Call(65001)
	if m, ok := getMode(os.Stdout); ok {
		setMode(os.Stdout, m|enableProcessedOutput|enableVirtualTerminalProcessing|enableWrapAtEOLOutput)
	}
}

// Size 返回可见窗口的列数与行数。
func Size() (int, int) {
	var info consoleScreenBufferInfo
	r, _, _ := procGetConsoleScreenBufferInfo.Call(os.Stdout.Fd(), uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		return 100, 30
	}
	w := int(info.window.right-info.window.left) + 1
	h := int(info.window.bottom-info.window.top) + 1
	if w <= 0 || h <= 0 {
		return 100, 30
	}
	return w, h
}

// MakeRaw 关闭行缓冲与回显，并开启 VT 输入（方向键以序列形式到达）。
func MakeRaw(f *os.File) (func(), error) {
	m, ok := getMode(f)
	if !ok {
		return func() {}, nil
	}
	old := m
	// 关掉行缓冲、回显与 Ctrl+C 的进程信号，让 ^C 以 0x03 到达，
	// 由界面统一处理并在退出时恢复终端状态（否则强退会留下 raw 模式）。
	nm := m &^ uint32(enableLineInput|enableEchoInput|enableProcessedInput)
	nm |= enableVirtualTerminalInput | enableWindowInput
	if !setMode(f, nm) {
		// 老系统不支持 VT 输入，退回仅关回显/行缓冲
		nm = m &^ uint32(enableEchoInput|enableLineInput)
		if !setMode(f, nm) {
			return func() {}, nil
		}
	}
	return func() { setMode(f, old) }, nil
}
