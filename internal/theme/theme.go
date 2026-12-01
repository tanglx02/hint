// Package theme 提供终端样式（16 色 ANSI，兼容浅色与深色终端）。
package theme

import "strings"

// NoColor 为 true 时所有样式退化为纯文本。
var NoColor bool

// Style 是一段可直接前缀输出的 ANSI 序列。
type Style string

const (
	Bold      Style = "\x1b[1m"
	Dim       Style = "\x1b[2m"
	Italic    Style = "\x1b[3m"
	Underline Style = "\x1b[4m"
	Strike    Style = "\x1b[9m"
	Reverse   Style = "\x1b[7m"

	Black   Style = "\x1b[30m"
	Red     Style = "\x1b[31m"
	Green   Style = "\x1b[32m"
	Yellow  Style = "\x1b[33m"
	Blue    Style = "\x1b[34m"
	Magenta Style = "\x1b[35m"
	Cyan    Style = "\x1b[36m"
	White   Style = "\x1b[37m"
	Gray    Style = "\x1b[90m"
)

// 常用组合
const (
	BoldCyan    = Bold + Cyan
	BoldBlue    = Bold + Blue
	BoldGreen   = Bold + Green
	BoldYellow  = Bold + Yellow
	BoldRed     = Bold + Red
	BoldMagenta = Bold + Magenta
	DimItalic   = Dim + Italic
	BoldReverse = Bold + Reverse
)

// Sprint 用当前样式包裹文本；空文本或禁用颜色时原样返回。
func (s Style) Sprint(parts ...string) string {
	t := strings.Join(parts, "")
	if NoColor || t == "" || s == "" {
		return t
	}
	return string(s) + t + "\x1b[0m"
}

// Paint 等价于 Style.Sprint。
func Paint(s Style, t string) string { return s.Sprint(t) }

// Strip 去掉字符串里的 ANSI 转义序列。
func Strip(s string) string {
	if !strings.ContainsRune(s, 0x1b) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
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
		b.WriteRune(r)
	}
	return b.String()
}
