// Package render 把工具的三类内容渲染成终端行。
package render

import (
	"strings"

	"hint/internal/md"
	"hint/internal/store"
	"hint/internal/theme"
	"hint/internal/width"
)

// 内容分段编号
const (
	SecHelp = iota
	SecExamples
	SecNotes
	SecAll
)

// SectionName 返回分段的显示名。
func SectionName(i int) string {
	switch i {
	case SecHelp:
		return "帮助"
	case SecExamples:
		return "示例"
	case SecNotes:
		return "笔记"
	case SecAll:
		return "全部"
	}
	return ""
}

// ParseSection 把命令行的段落名解析成编号，无法识别返回 -1。
func ParseSection(s string) int {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "帮助", "help", "h", "参数":
		return SecHelp
	case "示例", "例子", "example", "examples", "e", "用例":
		return SecExamples
	case "笔记", "note", "notes", "n", "备注":
		return SecNotes
	case "全部", "all", "a":
		return SecAll
	}
	return -1
}

// Build 渲染指定段落的全部行。
func Build(t *store.Tool, section, w int) []string {
	switch section {
	case SecHelp:
		return renderHelpSection(t, w)
	case SecExamples:
		return renderExamplesSection(t, w)
	case SecNotes:
		return renderNotesSection(t, w)
	}
	var out []string
	out = append(out, banner("帮助翻译", w)...)
	out = append(out, renderHelpSection(t, w)...)
	out = append(out, banner("常用示例", w)...)
	out = append(out, renderExamplesSection(t, w)...)
	out = append(out, banner("我的笔记", w)...)
	out = append(out, renderNotesSection(t, w)...)
	return out
}

func banner(title string, w int) []string {
	if w < 20 {
		w = 20
	}
	t := " " + title + " "
	pad := w - width.String(t) - 2
	if pad < 0 {
		pad = 0
	}
	line := theme.BoldCyan.Sprint(t) + theme.Dim.Sprint(strings.Repeat("─", pad))
	return []string{"", line, ""}
}

func emptyHint(text string) []string {
	return []string{theme.DimItalic.Sprint(text), ""}
}

// ---------- 帮助 ----------

type helpEntry struct {
	Key  string
	Desc []string
}

type helpItem struct {
	Free  string
	Entry *helpEntry
}

type helpGroup struct {
	Name  string
	Items []helpItem
}

func renderHelpSection(t *store.Tool, w int) []string {
	if !t.HasHelp {
		return emptyHint("（这一节还没写，在文件里加一个 ## 帮助 段落即可）")
	}
	groups := parseHelp(t.HelpSrc)
	var out []string
	for gi, g := range groups {
		if g.Name != "" {
			if gi > 0 || len(out) > 0 {
				out = append(out, "")
			}
			out = append(out, theme.BoldCyan.Sprint("▌ "+g.Name))
		}
		keyCol := 0
		for _, it := range g.Items {
			if it.Entry != nil {
				if n := width.String(it.Entry.Key); n > keyCol {
					keyCol = n
				}
			}
		}
		stacked := w < 52 || keyCol > w-20
		if stacked {
			keyCol = 0
		}
		for _, it := range g.Items {
			if it.Entry == nil {
				for _, ln := range md.Render(it.Free, w-2) {
					if strings.TrimSpace(theme.Strip(ln)) == "" {
						continue
					}
					out = append(out, "  "+theme.Gray.Sprint(ln))
				}
				continue
			}
			e := it.Entry
			if stacked {
				out = append(out, "  "+theme.BoldYellow.Sprint(e.Key))
				out = append(out, renderDesc(e.Desc, 6, w)...)
				continue
			}
			key := theme.BoldYellow.Sprint(width.Pad(e.Key, keyCol))
			descW := w - keyCol - 4
			lines := wrapRich(strings.Join(e.Desc, " "), descW)
			if len(lines) == 0 {
				out = append(out, "  "+key)
				continue
			}
			out = append(out, "  "+key+"  "+lines[0])
			pad := strings.Repeat(" ", keyCol+4)
			for _, ln := range lines[1:] {
				out = append(out, pad+ln)
			}
		}
	}
	out = append(out, "")
	return out
}

func renderDesc(desc []string, indent, w int) []string {
	if len(desc) == 0 {
		return nil
	}
	pad := strings.Repeat(" ", indent)
	var out []string
	for _, ln := range wrapRich(strings.Join(desc, " "), w-indent) {
		out = append(out, pad+ln)
	}
	return out
}

// wrapRich 用 markdown 行内规则折行（支持 `代码`、**粗体**），去掉首尾空行。
func wrapRich(text string, w int) []string {
	if w < 6 {
		w = 6
	}
	lines := md.Render(text, w)
	for len(lines) > 0 && strings.TrimSpace(theme.Strip(lines[0])) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(theme.Strip(lines[len(lines)-1])) == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func parseHelp(src string) []helpGroup {
	var groups []helpGroup
	cur := helpGroup{}
	last := -1 // cur.Items 里最近一个条目的下标，-1 表示当前没有可续写的条目

	push := func() {
		if cur.Name != "" || len(cur.Items) > 0 {
			groups = append(groups, cur)
		}
		cur = helpGroup{}
		last = -1
	}
	addEntry := func(key, desc string) {
		e := &helpEntry{Key: key}
		if desc != "" {
			e.Desc = append(e.Desc, desc)
		}
		cur.Items = append(cur.Items, helpItem{Entry: e})
		last = len(cur.Items) - 1
	}
	addFree := func(s string) {
		cur.Items = append(cur.Items, helpItem{Free: s})
		last = -1
	}

	for _, raw := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(raw) == "" {
			last = -1
			continue
		}
		trimmed := strings.TrimSpace(raw)
		if strings.HasPrefix(trimmed, "### ") || strings.HasPrefix(trimmed, "#### ") {
			push()
			name := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			cur.Name = strings.TrimSpace(strings.TrimRight(name, "#"))
			continue
		}
		indented := strings.HasPrefix(raw, " ") || strings.HasPrefix(raw, "	")
		if indented && last >= 0 {
			cur.Items[last].Entry.Desc = append(cur.Items[last].Entry.Desc, trimmed)
			continue
		}
		// markdown 列表项当成说明文字，不当成键
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") ||
			strings.HasPrefix(trimmed, "+ ") || orderedBullet(trimmed) {
			addFree(trimmed)
			continue
		}
		key, desc := splitKeyDesc(trimmed)
		if key == "" {
			continue
		}
		if !looksLikeKey(key) {
			addFree(strings.TrimSpace(raw))
			continue
		}
		if indented {
			key = "  " + key
		}
		addEntry(key, desc)
	}
	push()
	return groups
}

// orderedBullet 判断是不是 "1. xxx" 这种有序列表项。
func orderedBullet(s string) bool {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return i > 0 && i < len(s) && (s[i] == '.' || s[i] == ')') && i+1 < len(s) && s[i+1] == ' '
}

func looksLikeKey(s string) bool {
	if s == "" {
		return false
	}
	if strings.HasPrefix(s, "-") || strings.HasPrefix(s, "/") {
		return true
	}
	// 全 ASCII 且无空格
	for _, r := range s {
		if r > 0x7f || r == ' ' {
			return false
		}
	}
	return true
}

// splitKeyDesc 把一行拆成"键 + 说明"。支持三种写法：
//
//	-p <端口>    说明        两个以上空格分隔
//	-p <端口>	说明          制表符分隔
//	-vulnerable 说明         单个空格 + 中文开头（键必须是 ASCII）
func splitKeyDesc(line string) (string, string) {
	line = strings.TrimRight(line, " 	")
	if i := strings.IndexByte(line, '	'); i > 0 {
		return strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:])
	}
	for i := 0; i < len(line); i++ {
		if line[i] == ' ' && i+1 < len(line) && line[i+1] == ' ' {
			j := i
			for j < len(line) && line[j] == ' ' {
				j++
			}
			if k := strings.TrimSpace(line[:i]); k != "" {
				return k, strings.TrimSpace(line[j:])
			}
		}
	}
	// 单空格 + 紧跟中文：把空格前当键
	lastSpace := -1
	for i, r := range line {
		if r == ' ' {
			lastSpace = i
			continue
		}
		if lastSpace > 0 {
			if width.Rune(r) == 2 {
				return strings.TrimSpace(line[:lastSpace]), strings.TrimSpace(line[lastSpace:])
			}
			lastSpace = -1
		}
	}
	return strings.TrimSpace(line), ""
}

// wrapPlain 对纯文本按显示宽度折行（CJK 友好），返回不带样式的行。
func wrapPlain(s string, w int) []string {
	if w < 6 {
		w = 6
	}
	words := []string{}
	var cur strings.Builder
	for _, r := range s {
		if r == ' ' {
			if cur.Len() > 0 {
				words = append(words, cur.String())
				cur.Reset()
			}
			continue
		}
		if width.Rune(r) == 2 {
			if cur.Len() > 0 {
				words = append(words, cur.String())
				cur.Reset()
			}
			words = append(words, string(r))
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		words = append(words, cur.String())
	}
	var lines []string
	var line strings.Builder
	lw := 0
	for _, wd := range words {
		ww := width.String(wd)
		if lw > 0 && lw+1+ww > w {
			lines = append(lines, line.String())
			line.Reset()
			lw = 0
		}
		if lw > 0 {
			line.WriteByte(' ')
			lw++
		}
		if ww > w && lw == 0 {
			// 超长单词硬切
			rest := wd
			for width.String(rest) > w {
				head, tail := width.Cut(rest, w)
				lines = append(lines, head)
				rest = tail
			}
			line.WriteString(rest)
			lw = width.String(rest)
			continue
		}
		line.WriteString(wd)
		lw += ww
	}
	if lw > 0 {
		lines = append(lines, line.String())
	}
	return lines
}

// ---------- 示例 ----------

type exBlock struct {
	Code  bool
	Lines []string
	Lang  string
}

type example struct {
	Title  string
	Blocks []exBlock
}

func renderExamplesSection(t *store.Tool, w int) []string {
	if !t.HasExamples {
		return emptyHint("（这一节还没写，在文件里加一个 ## 示例 段落即可）")
	}
	exs := parseExamples(t.ExamplesSrc)
	var out []string
	for i, ex := range exs {
		if ex.Title != "" {
			if i > 0 {
				out = append(out, "")
			}
			out = append(out, theme.BoldCyan.Sprint("▌ "+ex.Title))
		}
		for _, b := range ex.Blocks {
			if b.Code {
				out = append(out, renderCommand(b.Lines, w)...)
				continue
			}
			text := strings.TrimSpace(strings.Join(b.Lines, "\n"))
			if text == "" {
				continue
			}
			for _, ln := range md.Render(text, w-4) {
				if strings.TrimSpace(theme.Strip(ln)) == "" {
					continue
				}
				out = append(out, "    "+ln)
			}
		}
	}
	out = append(out, "")
	return out
}

func renderCommand(lines []string, w int) []string {
	var out []string
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		for i, part := range wrapPlain(strings.TrimRight(ln, " "), w-4) {
			if i == 0 {
				out = append(out, "  "+theme.Green.Sprint("❯ ")+theme.BoldGreen.Sprint(part))
				continue
			}
			out = append(out, "    "+theme.BoldGreen.Sprint(part))
		}
	}
	return out
}

func parseExamples(src string) []example {
	var exs []example
	var cur example
	started := false
	lines := strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
	flush := func() {
		if started {
			exs = append(exs, cur)
		}
		cur = example{}
		started = false
	}
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "### ") || strings.HasPrefix(t, "#### ") {
			flush()
			cur.Title = strings.TrimSpace(strings.TrimLeft(t, "#"))
			cur.Title = strings.TrimSpace(strings.TrimRight(cur.Title, "#"))
			started = true
			continue
		}
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			marker := t[:3]
			lang := strings.TrimSpace(t[3:])
			var body []string
			j := i + 1
			for j < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[j]), marker) {
				body = append(body, lines[j])
				j++
			}
			started = true
			cur.Blocks = append(cur.Blocks, exBlock{Code: true, Lines: body, Lang: lang})
			i = j
			continue
		}
		if t == "" {
			started = started || len(cur.Blocks) > 0
			if len(cur.Blocks) > 0 {
				cur.Blocks = append(cur.Blocks, exBlock{Lines: []string{""}})
			}
			continue
		}
		started = true
		if n := len(cur.Blocks); n > 0 && !cur.Blocks[n-1].Code {
			cur.Blocks[n-1].Lines = append(cur.Blocks[n-1].Lines, lines[i])
		} else {
			cur.Blocks = append(cur.Blocks, exBlock{Lines: []string{lines[i]}})
		}
	}
	flush()
	return exs
}

// ---------- 笔记 ----------

func renderNotesSection(t *store.Tool, w int) []string {
	if !t.HasNotes {
		return emptyHint("（这一节还没写，在文件里加一个 ## 笔记 段落即可）")
	}
	return append(md.Render(t.NotesSrc, w), "")
}
