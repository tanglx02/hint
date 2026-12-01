package term

import (
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Key 表示一次按键。Name 为空时是普通字符输入（看 Rune）。
type Key struct {
	Name string
	Rune rune
}

func (k Key) Is(names ...string) bool {
	for _, n := range names {
		if k.Name == n {
			return true
		}
		if k.Name == "" && len(n) == 1 && k.Rune == rune(n[0]) {
			return true
		}
	}
	return false
}

// Reader 在后台逐字节读取 stdin，避免阻塞主循环。
type Reader struct {
	ch chan byte
}

func NewReader(f *os.File) *Reader {
	r := &Reader{ch: make(chan byte, 512)}
	go func() {
		buf := make([]byte, 1)
		for {
			n, err := f.Read(buf)
			if n > 0 {
				r.ch <- buf[0]
			}
			if err != nil {
				close(r.ch)
				return
			}
		}
	}()
	return r
}

func (r *Reader) next(d time.Duration) (byte, bool) {
	select {
	case b, ok := <-r.ch:
		return b, ok
	case <-time.After(d):
		return 0, false
	}
}

const escWait = 25 * time.Millisecond

// ReadKey 阻塞读一个逻辑按键。
func (r *Reader) ReadKey() Key {
	b, ok := <-r.ch
	if !ok {
		return Key{Name: "eof"}
	}
	return r.build(b)
}

// ReadKeyTimeout 在超时内读一个按键，超时返回 ok=false。
func (r *Reader) ReadKeyTimeout(d time.Duration) (Key, bool) {
	b, ok := r.next(d)
	if !ok {
		return Key{}, false
	}
	return r.build(b), true
}

func (r *Reader) build(b byte) Key {
	switch b {
	case 3:
		return Key{Name: "ctrl-c"}
	case 4:
		return Key{Name: "ctrl-d"}
	case 13, 10:
		return Key{Name: "enter"}
	case 9:
		return Key{Name: "tab"}
	case 127, 8:
		return Key{Name: "backspace"}
	case 27:
		b2, ok := r.next(escWait)
		if !ok {
			return Key{Name: "esc"}
		}
		if b2 == '[' || b2 == 'O' {
			var seq []byte
			for len(seq) < 8 {
				b3, ok := r.next(escWait)
				if !ok {
					break
				}
				seq = append(seq, b3)
				if b3 >= 0x40 && b3 <= 0x7e {
					break
				}
			}
			return parseCSI(string(seq))
		}
		return Key{Name: "esc"}
	case 0:
		// 老式 Windows 控制台的双字节扫描码
		b2, ok := r.next(escWait)
		if !ok {
			return Key{Name: "unknown"}
		}
		switch b2 {
		case 'H':
			return Key{Name: "up"}
		case 'P':
			return Key{Name: "down"}
		case 'K':
			return Key{Name: "left"}
		case 'M':
			return Key{Name: "right"}
		case 'G':
			return Key{Name: "home"}
		case 'O':
			return Key{Name: "end"}
		case 'I':
			return Key{Name: "pgup"}
		case 'Q':
			return Key{Name: "pgdn"}
		case 'S':
			return Key{Name: "delete"}
		}
		return Key{Name: "unknown"}
	}
	if b < 0x20 {
		return Key{Name: "ctrl-" + string(rune('a'+b-1))}
	}
	if b < 0x80 {
		return Key{Rune: rune(b)}
	}
	// UTF-8 多字节
	buf := []byte{b}
	for len(buf) < 4 && !utf8.FullRune(buf) {
		nb, ok := r.next(escWait * 4)
		if !ok {
			break
		}
		buf = append(buf, nb)
	}
	rr, _ := utf8.DecodeRune(buf)
	return Key{Rune: rr}
}

func parseCSI(seq string) Key {
	switch seq {
	case "A":
		return Key{Name: "up"}
	case "B":
		return Key{Name: "down"}
	case "C":
		return Key{Name: "right"}
	case "D":
		return Key{Name: "left"}
	case "H":
		return Key{Name: "home"}
	case "F":
		return Key{Name: "end"}
	case "Z":
		return Key{Name: "shift-tab"}
	}
	if strings.HasSuffix(seq, "~") {
		n, err := strconv.Atoi(strings.TrimSuffix(seq, "~"))
		if err == nil {
			switch n {
			case 1, 7:
				return Key{Name: "home"}
			case 2:
				return Key{Name: "insert"}
			case 3:
				return Key{Name: "delete"}
			case 4, 8:
				return Key{Name: "end"}
			case 5:
				return Key{Name: "pgup"}
			case 6:
				return Key{Name: "pgdn"}
			}
		}
	}
	return Key{Name: "unknown"}
}
