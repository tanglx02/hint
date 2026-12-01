// Package tui 提供交互式菜单与阅读器。
package tui

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"hint/internal/render"
	"hint/internal/store"
	"hint/internal/term"
	"hint/internal/theme"
	"hint/internal/width"
)

const (
	scrCats = iota
	scrTools
	scrDetail
)

type detailState struct {
	tool      *store.Tool
	tab       int
	scroll    int
	query     string
	hits      []int
	hitIdx    int
	searching bool
}

// App 是交互界面。
type App struct {
	st  *store.Store
	rd  *term.Reader
	out *bufio.Writer

	W, H int

	screen   int
	catIdx   int
	toolIdx  int
	tools    []*store.Tool
	filter   bool
	filterTx string

	d        detailState
	fromMenu bool
	status   string
	lastSize [2]int
}

// Run 启动交互界面。toolName 非空时直接进入该工具详情。
func Run(st *store.Store, toolName string, section int) error {
	term.Init()
	restore, _ := term.MakeRaw(os.Stdin)
	defer restore()

	a := &App{st: st, rd: term.NewReader(os.Stdin), out: bufio.NewWriter(os.Stdout)}
	a.out.WriteString("\x1b[?1049h\x1b[?25l\x1b[2J")
	defer func() {
		a.out.WriteString("\x1b[0m\x1b[?25h\x1b[?1049l")
		a.out.Flush()
	}()

	if toolName != "" {
		t := st.Find(toolName)
		if t == nil {
			return fmt.Errorf("没有收录 %q", toolName)
		}
		a.openDetail(t)
		a.d.tab = section
		a.fromMenu = false
	} else {
		a.screen = scrCats
	}
	return a.loop()
}

func (a *App) loop() error {
	for {
		a.draw()
		k, ok := a.rd.ReadKeyTimeout(200 * time.Millisecond)
		if !ok {
			// 无按键时检查窗口是否变化，变化则立即重排
			w, h := term.Size()
			if w != a.lastSize[0] || h != a.lastSize[1] {
				continue
			}
			continue
		}
		if a.handle(k) {
			return nil
		}
	}
}

// ---------- 状态切换 ----------

func (a *App) openCategory(i int) {
	if i < 0 || i >= len(a.st.Cats) {
		return
	}
	a.catIdx = i
	a.tools = a.st.Cats[i].Tools
	a.toolIdx = 0
	a.filterTx = ""
	a.filter = false
	a.screen = scrTools
}

func (a *App) openDetail(t *store.Tool) {
	a.d = detailState{tool: t, tab: render.SecHelp}
	a.screen = scrDetail
}

func (a *App) back() bool {
	switch a.screen {
	case scrDetail:
		if a.d.searching {
			a.d.searching = false
			a.d.query = ""
			return false
		}
		if a.fromMenu {
			a.screen = scrTools
			return false
		}
		return true
	case scrTools:
		if a.filterTx != "" || a.filter {
			a.filterTx = ""
			a.filter = false
			a.tools = a.st.Cats[a.catIdx].Tools
			a.toolIdx = 0
			return false
		}
		a.screen = scrCats
		return false
	}
	return true
}

func (a *App) visibleTools() []*store.Tool {
	if a.filterTx == "" {
		return a.tools
	}
	kw := strings.ToLower(a.filterTx)
	var out []*store.Tool
	for _, t := range a.tools {
		hay := strings.ToLower(t.Name + " " + t.Summary + " " + strings.Join(t.Tags, " ") + " " + strings.Join(t.Aliases, " "))
		if strings.Contains(hay, kw) {
			out = append(out, t)
		}
	}
	return out
}

// ---------- 事件 ----------

func (a *App) handle(k term.Key) bool {
	switch a.screen {
	case scrCats:
		return a.handleCats(k)
	case scrTools:
		return a.handleTools(k)
	case scrDetail:
		return a.handleDetail(k)
	}
	return false
}

func (a *App) handleCats(k term.Key) bool {
	switch {
	case k.Is("q", "ctrl-c"):
		return true
	case k.Is("up", "k"):
		if a.catIdx > 0 {
			a.catIdx--
		}
	case k.Is("down", "j"):
		if a.catIdx < len(a.st.Cats)-1 {
			a.catIdx++
		}
	case k.Is("home"):
		a.catIdx = 0
	case k.Is("end"):
		a.catIdx = len(a.st.Cats) - 1
	case k.Is("enter", "right", "l", "tab"):
		a.openCategory(a.catIdx)
	case k.Rune >= '1' && k.Rune <= '9':
		a.openCategory(int(k.Rune - '1'))
	case k.Is("esc"):
		return true
	}
	return false
}

func (a *App) handleTools(k term.Key) bool {
	list := a.visibleTools()
	if a.filter && !k.Is("esc", "enter") {
		switch {
		case k.Is("backspace"):
			if len(a.filterTx) > 0 {
				r := []rune(a.filterTx)
				a.filterTx = string(r[:len(r)-1])
			}
		case k.Rune != 0:
			a.filterTx += string(k.Rune)
		}
		a.toolIdx = 0
		if k.Is("ctrl-c") {
			a.filter = false
		}
		return false
	}
	switch {
	case k.Is("q", "ctrl-c"):
		return true
	case k.Is("esc", "left", "h", "backspace"):
		return a.back()
	case k.Is("up", "k"):
		if a.toolIdx > 0 {
			a.toolIdx--
		}
	case k.Is("down", "j"):
		if a.toolIdx < len(list)-1 {
			a.toolIdx++
		}
	case k.Is("home"):
		a.toolIdx = 0
	case k.Is("end"):
		a.toolIdx = len(list) - 1
	case k.Is("enter", "right", "l", "tab"):
		if a.toolIdx < len(list) {
			a.fromMenu = true
			a.openDetail(list[a.toolIdx])
		}
	case k.Rune == '/':
		a.filter = true
		a.filterTx = ""
		a.toolIdx = 0
	}
	return false
}

func (a *App) handleDetail(k term.Key) bool {
	d := &a.d
	if d.searching {
		switch {
		case k.Is("esc", "ctrl-c"):
			d.searching = false
			d.query = ""
		case k.Is("enter"):
			d.searching = false
			a.runSearch()
		case k.Is("backspace"):
			if len(d.query) > 0 {
				r := []rune(d.query)
				d.query = string(r[:len(r)-1])
			}
		case k.Rune != 0:
			d.query += string(k.Rune)
		}
		return false
	}
	area := a.areaHeight()
	switch {
	case k.Is("q", "ctrl-c"):
		return a.back()
	case k.Is("esc", "left", "h"):
		if k.Is("left", "h") && d.tab > render.SecHelp {
			// 左右键优先切页签
			d.tab--
			d.scroll = 0
			return false
		}
		return a.back()
	case k.Is("backspace"):
		return a.back()
	case k.Is("up", "k"):
		a.scrollBy(-1)
	case k.Is("down", "j"):
		a.scrollBy(1)
	case k.Is("pgdn", " "):
		a.scrollBy(area - 1)
	case k.Is("pgup", "b"):
		a.scrollBy(-(area - 1))
	case k.Is("ctrl-d"):
		a.scrollBy(area / 2)
	case k.Is("ctrl-u"):
		a.scrollBy(-area / 2)
	case k.Is("home", "g"):
		d.scroll = 0
	case k.Is("end", "G"):
		d.scroll = 1 << 20
	case k.Rune == '/':
		d.searching = true
		d.query = ""
		d.hits = nil
	case k.Is("n"):
		a.nextHit(1)
	case k.Is("N"):
		a.nextHit(-1)
	case k.Is("right", "l", "tab"):
		if d.tab < render.SecAll {
			d.tab++
			d.scroll = 0
		}
	case k.Is("shift-tab"):
		if d.tab > render.SecHelp {
			d.tab--
			d.scroll = 0
		}
	case k.Rune >= '1' && k.Rune <= '4':
		d.tab = int(k.Rune - '1')
		d.scroll = 0
	}
	return false
}

func (a *App) scrollBy(n int) {
	a.d.scroll += n
	if a.d.scroll < 0 {
		a.d.scroll = 0
	}
}

func (a *App) areaHeight() int {
	h := a.H - 3
	if h < 1 {
		h = 1
	}
	return h
}

func (a *App) plainContent() []string {
	old := theme.NoColor
	theme.NoColor = true
	lines := render.Build(a.d.tool, a.d.tab, a.W-2)
	theme.NoColor = old
	return lines
}

func (a *App) runSearch() {
	d := &a.d
	d.hits = nil
	d.hitIdx = 0
	q := strings.ToLower(strings.TrimSpace(d.query))
	if q == "" {
		return
	}
	plain := a.plainContent()
	for i, ln := range plain {
		if strings.Contains(strings.ToLower(ln), q) {
			d.hits = append(d.hits, i)
		}
	}
	if len(d.hits) > 0 {
		d.scroll = d.hits[0]
	}
}

func (a *App) nextHit(dir int) {
	d := &a.d
	if len(d.hits) == 0 {
		return
	}
	d.hitIdx += dir
	if d.hitIdx < 0 {
		d.hitIdx = len(d.hits) - 1
	}
	if d.hitIdx >= len(d.hits) {
		d.hitIdx = 0
	}
	d.scroll = d.hits[d.hitIdx]
}

// ---------- 绘制 ----------

func (a *App) draw() {
	w, h := term.Size()
	if w < 40 {
		w = 40
	}
	if h < 10 {
		h = 10
	}
	a.W, a.H = w-1, h
	a.lastSize = [2]int{w, h}

	lines := a.build()
	var b strings.Builder
	b.WriteString("\x1b[H")
	for i := 0; i < h; i++ {
		b.WriteString("\x1b[K")
		if i < len(lines) {
			b.WriteString(lines[i])
		}
		if i < h-1 {
			b.WriteString("\r\n")
		}
	}
	b.WriteString("\x1b[0m")
	a.out.WriteString(b.String())
	a.out.Flush()
}

func (a *App) build() []string {
	out := make([]string, 0, a.H)
	out = append(out, a.header())
	switch a.screen {
	case scrCats:
		out = append(out, a.rule())
		out = append(out, a.buildCats()...)
	case scrTools:
		out = append(out, a.rule())
		out = append(out, a.buildTools()...)
	case scrDetail:
		out = append(out, a.tabs())
		out = append(out, a.buildDetail()...)
	}
	// 底部固定 footer
	for len(out) < a.H-1 {
		out = append(out, "")
	}
	if len(out) > a.H-1 {
		out = out[:a.H-1]
	}
	out = append(out, a.footer())
	return out
}

func (a *App) header() string {
	left := theme.BoldCyan.Sprint("hint") + theme.Dim.Sprint(" · 终端命令速查")
	switch a.screen {
	case scrTools:
		left += theme.Dim.Sprint(" › ") + theme.Bold.Sprint(a.st.Cats[a.catIdx].Name)
	case scrDetail:
		cat := ""
		if c := a.catByID(a.d.tool.Category); c != nil {
			cat = c.Name
		}
		left = theme.BoldCyan.Sprint("hint") + theme.Dim.Sprint(" › ") +
			theme.Dim.Sprint(cat) + theme.Dim.Sprint(" › ") + theme.Bold.Sprint(a.d.tool.Name)
	}
	right := theme.Dim.Sprint(fmt.Sprintf("%d 分类 / %d 工具", len(a.st.Cats), a.st.Count()))
	return fit(left, right, a.W)
}

func (a *App) catByID(id string) *store.Category {
	for _, c := range a.st.Cats {
		if c.ID == id {
			return c
		}
	}
	return nil
}

func (a *App) rule() string {
	return theme.Dim.Sprint(strings.Repeat("─", a.W))
}

func (a *App) tabs() string {
	var b strings.Builder
	b.WriteString(" ")
	for i := render.SecHelp; i <= render.SecAll; i++ {
		name := render.SectionName(i)
		if i == render.SecAll {
			name = "全部"
		}
		label := fmt.Sprintf(" %d %s ", i+1, name)
		if i == a.d.tab {
			b.WriteString(theme.BoldReverse.Sprint(label))
		} else {
			b.WriteString(theme.Dim.Sprint(label))
		}
		b.WriteString(" ")
	}
	b.WriteString(theme.Dim.Sprint(" " + a.d.tool.Summary))
	return width.TruncateVisible(b.String(), a.W)
}

func (a *App) buildCats() []string {
	var out []string
	out = append(out, "")
	out = append(out, "  "+theme.Gray.Sprint("选择一个分类，回车进入"))
	out = append(out, "")
	area := a.areaHeight() - 3
	if area < 1 {
		area = 1
	}
	start := 0
	if a.catIdx >= area {
		start = a.catIdx - area + 1
	}
	for i := start; i < len(a.st.Cats) && i-start < area; i++ {
		c := a.st.Cats[i]
		num := "   "
		if i < 9 {
			num = fmt.Sprintf("%d. ", i+1)
		}
		label := num + theme.Bold.Sprint(c.Name)
		count := fmt.Sprintf("%d 个工具", len(c.Tools))
		body := fit(label, theme.Dim.Sprint(count), a.W-2)
		if i == a.catIdx {
			out = append(out, a.sel(theme.Strip(body), true))
			continue
		}
		out = append(out, "  "+body)
	}
	return out
}

func (a *App) buildTools() []string {
	list := a.visibleTools()
	var out []string
	out = append(out, "")
	area := a.areaHeight() - 1
	if area < 1 {
		area = 1
	}
	start := 0
	if a.toolIdx >= area {
		start = a.toolIdx - area + 1
	}
	if len(list) == 0 {
		out = append(out, "  "+theme.DimItalic.Sprint("没有匹配的工具"))
		return out
	}
	for i := start; i < len(list) && i-start < area; i++ {
		t := list[i]
		name := theme.Bold.Sprint(t.Name)
		if len(t.Aliases) > 0 {
			name += theme.Dim.Sprint(" (" + strings.Join(t.Aliases, ", ") + ")")
		}
		body := fit(name, theme.Dim.Sprint(t.Summary), a.W-2)
		if i == a.toolIdx {
			out = append(out, a.sel(theme.Strip(body), true))
			continue
		}
		out = append(out, "  "+body)
	}
	return out
}

func (a *App) buildDetail() []string {
	lines := render.Build(a.d.tool, a.d.tab, a.W-2)
	area := a.areaHeight()
	maxScroll := len(lines) - area
	if maxScroll < 0 {
		maxScroll = 0
	}
	if a.d.scroll > maxScroll {
		a.d.scroll = maxScroll
	}
	if a.d.scroll < 0 {
		a.d.scroll = 0
	}
	var out []string
	for i := 0; i < area; i++ {
		idx := a.d.scroll + i
		if idx >= len(lines) {
			out = append(out, "")
			continue
		}
		out = append(out, " "+lines[idx])
	}
	return out
}

func (a *App) footer() string {
	var left string
	switch {
	case a.d.searching:
		left = " " + theme.Bold.Sprint("/") + a.d.query + theme.Reverse.Sprint(" ")
		hint := theme.Dim.Sprint("  回车搜索 · esc 取消")
		return width.TruncateVisible(left+hint, a.W)
	case a.screen == scrTools && a.filter:
		left = " " + theme.Bold.Sprint("筛选 ") + a.filterTx + theme.Reverse.Sprint(" ")
		hint := theme.Dim.Sprint("  回车确认 · esc 清空")
		return width.TruncateVisible(left+hint, a.W)
	}
	var hintText string
	switch a.screen {
	case scrCats:
		hintText = "↑↓ 选择   ↵ 进入   q 退出"
	case scrTools:
		if a.filterTx != "" {
			hintText = fmt.Sprintf("筛选:%s   ↑↓ 选择   ↵ 查看   esc 清除/返回   q 退出", a.filterTx)
		} else {
			hintText = "↑↓ 选择   ↵ 查看   / 筛选   esc 返回   q 退出"
		}
	case scrDetail:
		pos := ""
		if len(a.d.hits) > 0 {
			pos = fmt.Sprintf("  [%d/%d]", a.d.hitIdx+1, len(a.d.hits))
		}
		hintText = "↑↓/空格 滚动   / 搜索   n 下一个   1-4 切页   esc 返回   q 退出" + pos
	}
	return " " + theme.Dim.Sprint(width.TruncateVisible(hintText, a.W-1))
}

func (a *App) sel(text string, mark bool) string {
	prefix := "  "
	if mark {
		prefix = "❯ "
	}
	s := width.PadVisible(prefix+text, a.W)
	if theme.NoColor {
		return s
	}
	return theme.Reverse.Sprint(width.TruncateVisible(s, a.W))
}

// fit 把右侧文字贴到行尾。
func fit(left, right string, w int) string {
	rw := width.Visible(right)
	lw := width.Visible(left)
	gap := w - lw - rw
	if gap < 1 {
		return width.TruncateVisible(left, w)
	}
	return left + strings.Repeat(" ", gap) + right
}
