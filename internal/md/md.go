// Package md 是一个面向终端的极简 markdown 渲染器。
// 只支持笔记/说明里常见的那一小撮语法，重点是把排版做到中英文混排都对齐。
package md

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"hint/internal/theme"
	"hint/internal/width"
)

type flag uint8

const (
	fBold flag = 1 << iota
	fItalic
	fCode
	fLink
	fStrike
)

type cell struct {
	r rune
	f flag
}

type renderer struct {
	w   int
	out []string
}

var (
	headingRe = regexp.MustCompile(`^(#{1,6})\s+(.*)$`)
	listRe    = regexp.MustCompile(`^(\s*)([-*+]|\d{1,3}[.)])\s+(.*)$`)
	sepRe     = regexp.MustCompile(`^[\s|:\-]+$`)
	taskRe    = regexp.MustCompile(`^\[([ xX])\]\s+(.*)$`)
)

// Render 把 markdown 渲染成终端行（含 ANSI 样式）。
func Render(src string, w int) []string {
	if w < 20 {
		w = 20
	}
	r := &renderer{w: w}
	lines := strings.Split(normalize(src), "\n")
	r.blocks(lines)
	for len(r.out) > 0 && r.out[len(r.out)-1] == "" {
		r.out = r.out[:len(r.out)-1]
	}
	return r.out
}

func normalize(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "\t", "    ")
	return strings.TrimRight(s, "\n")
}

func (r *renderer) blank() {
	if len(r.out) > 0 && r.out[len(r.out)-1] != "" {
		r.out = append(r.out, "")
	}
}

func isHR(t string) bool {
	t = strings.TrimSpace(t)
	if len(t) < 3 {
		return false
	}
	c := t[0]
	if c != '-' && c != '*' && c != '_' {
		return false
	}
	n := 0
	for i := 0; i < len(t); i++ {
		switch t[i] {
		case c:
			n++
		case ' ', '	':
		default:
			return false
		}
	}
	return n >= 3
}

func isFence(t string) bool {
	return strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~")
}

func (r *renderer) blocks(lines []string) {
	i := 0
	for i < len(lines) {
		line := lines[i]
		t := strings.TrimSpace(line)
		switch {
		case t == "":
			i++
		case isFence(t):
			marker := t[:3]
			lang := strings.TrimSpace(t[3:])
			var body []string
			j := i + 1
			for j < len(lines) {
				if strings.HasPrefix(strings.TrimSpace(lines[j]), marker) {
					break
				}
				body = append(body, lines[j])
				j++
			}
			r.codeBlock(lang, body)
			i = j + 1
		case headingRe.MatchString(t):
			m := headingRe.FindStringSubmatch(t)
			r.heading(len(m[1]), strings.TrimSpace(strings.TrimRight(m[2], "#")))
			i++
		case isHR(t):
			r.hr()
			i++
		case strings.HasPrefix(t, ">"):
			var quote []string
			j := i
			for j < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[j]), ">") {
				q := strings.TrimSpace(lines[j])
				q = strings.TrimPrefix(q, ">")
				quote = append(quote, strings.TrimPrefix(q, " "))
				j++
			}
			r.quote(quote)
			i = j
		case strings.HasPrefix(t, "|") && i+1 < len(lines) && isTableSep(lines[i+1]):
			i = r.table(lines, i)
		case listRe.MatchString(line):
			i += r.list(lines[i:])
		default:
			j := i
			var para []string
			for j < len(lines) && (j == i || !isBlockStart(lines[j])) {
				para = append(para, strings.TrimSpace(lines[j]))
				j++
			}
			if len(para) == 0 {
				i++
				continue
			}
			r.paragraph(strings.Join(para, " "))
			i = j
		}
	}
}

func isBlockStart(line string) bool {
	t := strings.TrimSpace(line)
	if t == "" || isFence(t) || isHR(t) || strings.HasPrefix(t, ">") {
		return true
	}
	if headingRe.MatchString(t) || listRe.MatchString(line) {
		return true
	}
	if strings.HasPrefix(t, "|") {
		return true
	}
	return false
}

func isTableSep(line string) bool {
	t := strings.TrimSpace(line)
	if !strings.Contains(t, "-") {
		return false
	}
	return sepRe.MatchString(t) && strings.Contains(t, "|")
}

func (r *renderer) paragraph(text string) {
	lines := wrapCells(r.inline(text), "", "", r.w)
	r.out = append(r.out, lines...)
	r.blank()
}

func (r *renderer) heading(level int, text string) {
	cells := r.inline(text)
	var st theme.Style
	switch level {
	case 1:
		st = theme.BoldCyan
	case 2:
		st = theme.BoldCyan
	case 3:
		st = theme.Bold
	default:
		st = theme.Bold + theme.Gray
	}
	r.blank()
	for _, ln := range wrapCells(cells, "", "", r.w) {
		r.out = append(r.out, st.Sprint(ln))
	}
	if level == 1 {
		r.out = append(r.out, theme.Dim.Sprint(strings.Repeat("─", r.w)))
	}
	r.blank()
}

func (r *renderer) hr() {
	r.blank()
	r.out = append(r.out, theme.Dim.Sprint(strings.Repeat("─", r.w)))
	r.blank()
}

func (r *renderer) quote(lines []string) {
	r.blank()
	body := Render(strings.Join(lines, "\n"), r.w-2)
	for _, ln := range body {
		r.out = append(r.out, theme.Dim.Sprint("▏ ")+theme.DimItalic.Sprint(ln))
	}
	r.blank()
}

func (r *renderer) codeBlock(lang string, body []string) {
	r.blank()
	bar := theme.Dim.Sprint("│ ")
	avail := r.w - 2
	if avail < 10 {
		avail = 10
	}
	if lang != "" {
		r.out = append(r.out, theme.Dim.Sprint("│ ")+theme.Gray.Sprint(lang))
	}
	for _, ln := range body {
		if strings.TrimSpace(ln) == "" {
			r.out = append(r.out, bar)
			continue
		}
		for _, part := range wrapCells(toCells(ln), "", "", avail) {
			r.out = append(r.out, bar+theme.Green.Sprint(part))
		}
	}
	r.blank()
}

func (r *renderer) list(lines []string) int {
	i := 0
	for i < len(lines) {
		m := listRe.FindStringSubmatch(lines[i])
		if m == nil {
			break
		}
		indent := len(m[1]) / 2
		if indent > 3 {
			indent = 3
		}
		marker := m[2]
		text := m[3]
		bullet := "•"
		switch indent {
		case 1:
			bullet = "◦"
		case 2, 3:
			bullet = "▪"
		}
		if len(marker) > 1 && marker[0] >= '0' && marker[0] <= '9' {
			bullet = strings.TrimRight(marker, ".)") + "."
		}
		if tm := taskRe.FindStringSubmatch(text); tm != nil {
			if tm[1] == " " {
				bullet = "☐"
			} else {
				bullet = "☑"
			}
			text = tm[2]
		}
		prefix := strings.Repeat("  ", indent) + bullet + " "
		cont := strings.Repeat(" ", width.String(prefix))
		cells := r.inline(text)
		for _, ln := range wrapCells(cells, prefix, cont, r.w) {
			if strings.HasPrefix(ln, prefix) {
				r.out = append(r.out, strings.Repeat("  ", indent)+theme.Cyan.Sprint(bullet)+" "+strings.TrimPrefix(ln, prefix))
			} else {
				r.out = append(r.out, ln)
			}
		}
		i++
		// 吸收缩进的续行
		for i < len(lines) {
			nt := strings.TrimSpace(lines[i])
			if nt == "" {
				break
			}
			nm := listRe.FindStringSubmatch(lines[i])
			if nm != nil {
				break
			}
			if !strings.HasPrefix(lines[i], "  ") && !strings.HasPrefix(lines[i], "\t") {
				break
			}
			pad := strings.Repeat(" ", width.String(prefix))
			for _, ln := range wrapCells(r.inline(nt), pad, pad, r.w) {
				r.out = append(r.out, ln)
			}
			i++
		}
	}
	r.blank()
	return i
}

func (r *renderer) table(lines []string, start int) int {
	var rows [][]string
	i := start
	for i < len(lines) {
		t := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(t, "|") {
			break
		}
		if i == start+1 && isTableSep(lines[i]) {
			i++
			continue
		}
		rows = append(rows, splitRow(t))
		i++
	}
	if len(rows) == 0 {
		return start + 1
	}
	cols := 0
	for _, row := range rows {
		if len(row) > cols {
			cols = len(row)
		}
	}
	if cols == 0 {
		return i
	}
	for k := range rows {
		for len(rows[k]) < cols {
			rows[k] = append(rows[k], "")
		}
	}
	const gap = 2
	// 按内容宽度分配列宽
	widths := make([]int, cols)
	for c := 0; c < cols; c++ {
		for _, row := range rows {
			if n := width.String(row[c]); n > widths[c] {
				widths[c] = n
			}
		}
		if widths[c] > 30 {
			widths[c] = 30
		}
	}
	total := gap * (cols - 1)
	for _, w := range widths {
		total += w
	}
	for total > r.w {
		// 压最宽的列
		bi, bw := -1, 0
		for c, w := range widths {
			if w > bw {
				bi, bw = c, w
			}
		}
		if bi < 0 || widths[bi] <= 6 {
			break
		}
		widths[bi]--
		total--
	}

	r.blank()
	for ci, row := range rows {
		// 每行内容按列宽折行
		cellLines := make([][]string, cols)
		height := 1
		for c := 0; c < cols; c++ {
			cellLines[c] = wrapCells(r.inline(row[c]), "", "", widths[c])
			if len(cellLines[c]) > height {
				height = len(cellLines[c])
			}
		}
		for h := 0; h < height; h++ {
			var b strings.Builder
			for c := 0; c < cols; c++ {
				seg := ""
				if h < len(cellLines[c]) {
					seg = cellLines[c][h]
				}
				seg = width.PadVisible(seg, widths[c])
				if c == 0 && ci > 0 {
					seg = theme.Cyan.Sprint(seg)
				}
				if ci == 0 {
					seg = theme.Bold.Sprint(theme.Strip(seg))
				}
				if c > 0 {
					b.WriteString(strings.Repeat(" ", gap))
				}
				b.WriteString(seg)
			}
			r.out = append(r.out, strings.TrimRight(b.String(), " "))
		}
		if ci == 0 {
			var b strings.Builder
			for c := 0; c < cols; c++ {
				if c > 0 {
					b.WriteString(strings.Repeat(" ", gap))
				}
				b.WriteString(strings.Repeat("─", widths[c]))
			}
			r.out = append(r.out, theme.Dim.Sprint(b.String()))
		}
	}
	r.blank()
	return i
}

func splitRow(line string) []string {
	s := strings.TrimSpace(line)
	s = strings.TrimPrefix(s, "|")
	s = strings.TrimSuffix(s, "|")
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

// ---------- 行内解析 ----------

func (r *renderer) inline(s string) []cell {
	var out []cell
	parse := func(string, flag) {}
	parse = func(s string, base flag) {
		i := 0
		for i < len(s) {
			c := s[i]
			switch c {
			case '\\':
				if i+1 < len(s) {
					rr, size := utf8.DecodeRuneInString(s[i+1:])
					out = append(out, cell{rr, base})
					i += 1 + size
					continue
				}
			case '`':
				if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
					for _, rr := range s[i+1 : i+1+j] {
						out = append(out, cell{rr, base | fCode})
					}
					i += 1 + j + 1
					continue
				}
			case '*', '_':
				if c == '_' && i > 0 {
					prev, _ := utf8.DecodeLastRuneInString(s[:i])
					if isAlnum(prev) {
						break
					}
				}
				if i+1 < len(s) && s[i+1] == c {
					if j := strings.Index(s[i+2:], string(c)+string(c)); j > 0 {
						parse(s[i+2:i+2+j], base|fBold)
						i += 2 + j + 2
						continue
					}
				}
				if j := strings.IndexByte(s[i+1:], c); j > 0 {
					parse(s[i+1:i+1+j], base|fItalic)
					i += 1 + j + 1
					continue
				}
			case '~':
				if i+1 < len(s) && s[i+1] == '~' {
					if j := strings.Index(s[i+2:], "~~"); j > 0 {
						parse(s[i+2:i+2+j], base|fStrike)
						i += 2 + j + 2
						continue
					}
				}
			case '[':
				if j := strings.IndexByte(s[i+1:], ']'); j > 0 {
					text := s[i+1 : i+1+j]
					k := i + 1 + j + 1
					if k < len(s) && s[k] == '(' {
						if m := strings.IndexByte(s[k+1:], ')'); m > 0 {
							url := s[k+1 : k+1+m]
							parse(text, base|fLink)
							if url != text {
								out = append(out, cell{' ', base})
								for _, rr := range "⟨" + url + "⟩" {
									out = append(out, cell{rr, base | fLink})
								}
							}
							i = k + 1 + m + 1
							continue
						}
					}
				}
			}
			rr, size := utf8.DecodeRuneInString(s[i:])
			out = append(out, cell{rr, base})
			i += size
		}
	}
	parse(s, 0)
	return out
}

func isAlnum(r rune) bool {
	return r == '_' || (r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
}

func toCells(s string) []cell {
	out := make([]cell, 0, len(s))
	for _, r := range s {
		out = append(out, cell{r, 0})
	}
	return out
}

func cellsWidth(cs []cell) int {
	n := 0
	for _, c := range cs {
		n += width.Rune(c.r)
	}
	return n
}

func styleOpen(f flag) string {
	if theme.NoColor || f == 0 {
		return ""
	}
	var b strings.Builder
	if f&fBold != 0 {
		b.WriteString(string(theme.Bold))
	}
	if f&fItalic != 0 {
		b.WriteString(string(theme.Italic))
	}
	if f&fStrike != 0 {
		b.WriteString(string(theme.Strike))
	}
	if f&fCode != 0 {
		b.WriteString(string(theme.Magenta))
	}
	if f&fLink != 0 {
		b.WriteString("\x1b[4;34m")
	}
	return b.String()
}

func emit(cs []cell) string {
	if len(cs) == 0 {
		return ""
	}
	if theme.NoColor {
		var b strings.Builder
		for _, c := range cs {
			b.WriteRune(c.r)
		}
		return b.String()
	}
	var b strings.Builder
	cur := flag(255)
	for _, c := range cs {
		if c.f != cur {
			if cur != 255 {
				b.WriteString("\x1b[0m")
			}
			b.WriteString(styleOpen(c.f))
			cur = c.f
		}
		b.WriteRune(c.r)
	}
	if cur != 255 {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

func trimRightCells(cs []cell) []cell {
	for len(cs) > 0 && cs[len(cs)-1].r == ' ' {
		cs = cs[:len(cs)-1]
	}
	return cs
}

func trimLeftCells(cs []cell) []cell {
	for len(cs) > 0 && cs[0].r == ' ' {
		cs = cs[1:]
	}
	return cs
}

func isCJK(r rune) bool {
	return width.Rune(r) == 2
}

// closingPunct 是行首禁则字符：这些标点不允许出现在一行开头。
var closingPunct = map[rune]bool{
	'。': true, '，': true, '、': true, '；': true, '：': true, '？': true, '！': true,
	'）': true, '】': true, '》': true, '」': true, '』': true, '”': true, '’': true,
	'〉': true, '…': true, '·': true, '—': true, '～': true,
	',': true, '.': true, ';': true, '?': true, '!': true, ')': true, ']': true, '}': true,
}

func hasWide(cs []cell) bool {
	for _, c := range cs {
		if width.Rune(c.r) == 2 {
			return true
		}
	}
	return false
}

// wrapCells 按显示宽度折行，prefix 用于首行、cont 用于续行。
func wrapCells(cs []cell, prefix, cont string, w int) []string {
	pw := width.String(prefix)
	cw := width.String(cont)
	var lines []string
	cur := []cell{}
	curw := 0
	avail := w - pw
	if avail < 6 {
		avail = 6
	}
	// 中文文本预留 2 列，给"标点不落行首"的回退留空间
	limit := avail
	if hasWide(cs) {
		limit = avail - 2
		if limit < 6 {
			limit = 6
		}
	}
	full := func() {
		lines = append(lines, prefix+emit(trimRightCells(cur)))
		cur = nil
		curw = 0
		avail = w - cw
		if avail < 6 {
			avail = 6
		}
		limit = avail
		if hasWide(cs) {
			limit = avail - 2
			if limit < 6 {
				limit = 6
			}
		}
		prefix = cont
	}
	toks := tokenize(cs)
	for _, t := range toks {
		tw := cellsWidth(t)
		if len(cur) == 0 && len(t) == 1 && t[0].r == ' ' {
			continue
		}
		if curw+tw <= limit {
			cur = append(cur, t...)
			curw += tw
			continue
		}
		// 标点不落行首：允许吃掉预留的那两列
		if len(cur) > 0 && len(t) == 1 && closingPunct[t[0].r] && curw+tw <= avail {
			cur = append(cur, t...)
			curw += tw
			continue
		}
		if len(cur) > 0 {
			full()
			if len(t) == 1 && t[0].r == ' ' {
				continue
			}
		}
		// 单词本身比整行还宽 → 硬切
		for tw > limit {
			n := 0
			k := 0
			for k < len(t) {
				rw := width.Rune(t[k].r)
				if n+rw > limit {
					break
				}
				n += rw
				k++
			}
			if k == 0 {
				break
			}
			cur = append(cur, t[:k]...)
			curw = cellsWidth(cur)
			full()
			t = t[k:]
			tw = cellsWidth(t)
		}
		if len(t) > 0 {
			cur = append(cur, t...)
			curw += tw
		}
	}
	if len(cur) > 0 || len(lines) == 0 {
		lines = append(lines, prefix+emit(trimRightCells(cur)))
	}
	return lines
}

type token []cell

func tokenize(cs []cell) []token {
	var toks []token
	var word []cell
	flush := func() {
		if len(word) > 0 {
			toks = append(toks, token(word))
			word = nil
		}
	}
	for _, c := range cs {
		switch {
		case c.r == '\n':
			flush()
			toks = append(toks, token{{'\n', c.f}})
		case c.r == ' ':
			flush()
			toks = append(toks, token{c})
		case isCJK(c.r) && closingPunct[c.r]:
			// 中文标点紧贴前一个字符，保证它不会跑到行首
			if len(word) > 0 {
				flush()
				toks[len(toks)-1] = append(toks[len(toks)-1], c)
				continue
			}
			if n := len(toks); n > 0 && !(len(toks[n-1]) == 1 && toks[n-1][0].r == ' ') {
				toks[n-1] = append(toks[n-1], c)
				continue
			}
			toks = append(toks, token{c})
		case isCJK(c.r):
			flush()
			toks = append(toks, token{c})
		default:
			word = append(word, c)
		}
	}
	flush()
	return toks
}
