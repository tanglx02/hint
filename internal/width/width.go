// Package width 计算字符串在终端里占用的列数（CJK 宽字符按 2 列算）。
package width

import (
	"strings"
	"unicode/utf8"
)

type span struct{ lo, hi rune }

// East Asian Wide / Fullwidth 区间。
var wide = []span{
	{0x1100, 0x115F}, {0x2E80, 0x303E}, {0x3041, 0x33FF},
	{0x3400, 0x4DBF}, {0x4E00, 0x9FFF}, {0xA000, 0xA4CF},
	{0xA960, 0xA97F}, {0xAC00, 0xD7A3}, {0xF900, 0xFAFF},
	{0xFE10, 0xFE19}, {0xFE30, 0xFE6F}, {0xFF00, 0xFF60},
	{0xFFE0, 0xFFE6}, {0x1F300, 0x1F64F}, {0x1F680, 0x1F6FF},
	{0x1F900, 0x1F9FF}, {0x20000, 0x2FFFD}, {0x30000, 0x3FFFD},
}

var zero = []span{
	{0x0300, 0x036F}, {0x200B, 0x200F}, {0x2028, 0x202E},
	{0x2060, 0x206F}, {0xFE00, 0xFE0F}, {0xFEFF, 0xFEFF},
}

func in(t []span, r rune) bool {
	for _, s := range t {
		if r >= s.lo && r <= s.hi {
			return true
		}
	}
	return false
}

// Rune 返回单个字符的显示宽度。
func Rune(r rune) int {
	switch {
	case r == 0:
		return 0
	case r < 0x20 || r == 0x7F:
		return 0
	case r < 0x7F:
		return 1
	}
	if in(zero, r) {
		return 0
	}
	if in(wide, r) {
		return 2
	}
	return 1
}

// String 返回字符串的显示宽度。
func String(s string) int {
	n := 0
	for _, r := range s {
		n += Rune(r)
	}
	return n
}

// Truncate 按显示宽度截断，超出时补省略号。
func Truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if String(s) <= w {
		return s
	}
	// 预留省略号的位置
	limit := w - 1
	n := 0
	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		rw := Rune(r)
		if n+rw > limit {
			break
		}
		n += rw
		i += size
	}
	return s[:i] + "…"
}

// Pad 右侧补空格到指定显示宽度（已超出则原样返回）。
func Pad(s string, w int) string {
	n := String(s)
	if n >= w {
		return s
	}
	return s + spaces(w-n)
}

// PadLeft 左侧补空格。
func PadLeft(s string, w int) string {
	n := String(s)
	if n >= w {
		return s
	}
	return spaces(w-n) + s
}

// Cut 按显示宽度切分，返回前 w 列与剩余部分。
func Cut(s string, w int) (string, string) {
	n := 0
	i := 0
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		rw := Rune(r)
		if n+rw > w {
			break
		}
		n += rw
		i += size
	}
	return s[:i], s[i:]
}

// Visible 返回忽略 ANSI 转义序列后的显示宽度。
func Visible(s string) int {
	n := 0
	skip := false
	for _, r := range s {
		if skip {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				skip = false
			}
			continue
		}
		if r == 0x1b {
			skip = true
			continue
		}
		n += Rune(r)
	}
	return n
}

// PadVisible 按可见宽度右侧补空格。
func PadVisible(s string, w int) string {
	n := Visible(s)
	if n >= w {
		return s
	}
	return s + spaces(w-n)
}

// TruncateVisible 按可见宽度截断（保留 ANSI 前缀）。
func TruncateVisible(s string, w int) string {
	if Visible(s) <= w {
		return s
	}
	limit := w - 1
	if limit < 0 {
		limit = 0
	}
	n := 0
	i := 0
	skip := false
	for i < len(s) {
		r, size := utf8.DecodeRuneInString(s[i:])
		if skip {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				skip = false
			}
			i += size
			continue
		}
		if r == 0x1b {
			skip = true
			i += size
			continue
		}
		rw := Rune(r)
		if n+rw > limit {
			break
		}
		n += rw
		i += size
	}
	if strings.IndexByte(s, 0x1b) >= 0 {
		return s[:i] + "\x1b[0m…"
	}
	return s[:i] + "…"
}

func spaces(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = ' '
	}
	return string(b)
}

// Spaces 返回 n 个空格。
func Spaces(n int) string {
	if n <= 0 {
		return ""
	}
	return spaces(n)
}
