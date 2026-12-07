// hint — 终端命令速查工具。
//
// 只做三件事：把英文 help 的中文翻译、常用示例、自己的踩坑笔记，
// 在终端里排版好看地呈现出来。它不执行任何命令，也不联网。
package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"hint/internal/audit"
	"hint/internal/render"
	"hint/internal/store"
	"hint/internal/term"
	"hint/internal/theme"
	"hint/internal/tui"
	"hint/internal/width"
)

//go:embed all:data
var seedFS embed.FS

const version = "1.2.1"

type options struct {
	noColor bool
	noTUI   bool
	all     bool
	quiet   bool
	json    bool
	noPush  bool
	web     bool
	port    int
	width   int
	dir     string
	cat     string
	summary string
	msg     string
	args    []string
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(argv []string) int {
	opts, err := parseArgs(argv)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 2
	}
	if opts.noColor || os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" ||
		!term.IsTerminal(os.Stdout) {
		theme.NoColor = true
	}

	if len(opts.args) > 0 {
		switch opts.args[0] {
		case "help", "-h", "--help":
			printHelp()
			return 0
		case "version", "-v", "--version":
			fmt.Println("hint " + version)
			return 0
		case "check":
			return cmdCheck(opts)
		case "hooks":
			return cmdHooks(opts)
		}
	}

	root := opts.dir
	var rinfo *Root
	if root == "" {
		rinfo, err = resolveDataRoot()
		if err != nil {
			fmt.Fprintln(os.Stderr, "hint: "+err.Error())
			return 1
		}
		root = rinfo.Path
		if rinfo.Fresh {
			fmt.Fprintln(os.Stderr, theme.Yellow.Sprint("hint: 没找到数据目录，已把内置样例释放到 ")+root)
			fmt.Fprintln(os.Stderr, theme.Dim.Sprint("      不想让它待在用户目录：hint move <目标目录>，再按提示设 HINT_HOME"))
		}
	}

	if len(opts.args) > 0 {
		switch opts.args[0] {
		case "where", "data":
			if opts.all && rinfo != nil {
				printRootChain(rinfo)
				return 0
			}
			fmt.Println(root)
			return 0
		case "init":
			return cmdInit(opts)
		case "move", "mv":
			return cmdMove(opts, root)
		case "web":
			return cmdWeb(opts, root)
		}
	}

	if opts.web {
		return cmdWeb(opts, root)
	}

	st, lerr := loadStore(root)
	if lerr != nil {
		// 新建分类/条目、备份这些操作在空目录里也要能用
		st = &store.Store{Root: root}
	}

	// 新增与备份类子命令（如果刚好有同名工具，优先当工具查）
	if len(opts.args) > 0 && st.Find(opts.args[0]) == nil {
		switch opts.args[0] {
		case "new", "add":
			return cmdNew(opts, root, st)
		case "newcat", "category", "cat":
			return cmdNewCat(opts, root, st)
		case "save", "commit":
			return cmdSave(opts, root)
		case "export", "backup", "zip":
			return cmdExport(opts, root)
		}
	}

	if lerr != nil {
		fmt.Fprintln(os.Stderr, "hint: "+lerr.Error())
		return 1
	}

	if len(opts.args) == 0 {
		if interactive(opts) && len(st.Cats) > 0 {
			if err := tui.Run(st, "", render.SecHelp); err != nil {
				fmt.Fprintln(os.Stderr, "hint: "+err.Error())
				return 1
			}
			return 0
		}
		printCats(st)
		return 0
	}

	switch opts.args[0] {
	case "list", "ls":
		printCats(st)
		return 0
	case "search", "find", "s":
		kw := strings.Join(opts.args[1:], " ")
		if kw == "" {
			fmt.Fprintln(os.Stderr, "用法: hint search <关键词>")
			return 2
		}
		return cmdSearch(st, kw)
	case "menu", "ui":
		if err := tui.Run(st, "", render.SecHelp); err != nil {
			fmt.Fprintln(os.Stderr, "hint: "+err.Error())
			return 1
		}
		return 0
	}

	// 剩下的当作工具名
	name := opts.args[0]
	t := st.Find(name)
	if t == nil {
		fmt.Fprintf(os.Stderr, "hint: 没有收录 %q\n", name)
		if s := suggest(st, name); s != "" {
			fmt.Fprintf(os.Stderr, "      你是不是想找: %s\n", s)
		}
		fmt.Fprintln(os.Stderr, "      用 hint list 看全部，或 hint <工具名> 直接查看")
		return 1
	}
	sec := render.SecHelp
	if len(opts.args) > 1 {
		if s := render.ParseSection(opts.args[1]); s >= 0 {
			sec = s
		} else if t2 := st.Find(opts.args[1]); t2 != nil {
			t = t2
		}
	}
	if opts.all {
		sec = render.SecAll
	}
	if interactive(opts) {
		if err := tui.Run(st, t.Name, sec); err != nil {
			fmt.Fprintln(os.Stderr, "hint: "+err.Error())
			return 1
		}
		return 0
	}
	return printTool(t, sec, plainWidth(opts.width))
}

func parseArgs(argv []string) (*options, error) {
	o := &options{}
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		switch {
		case a == "--no-color" || a == "-nc":
			o.noColor = true
		case a == "--print" || a == "-p":
			o.noTUI = true
		case a == "--all" || a == "-a":
			o.all = true
		case a == "--quiet" || a == "--no-summary":
			o.quiet = true
		case a == "--json":
			o.json = true
		case a == "--no-push" || a == "--local":
			o.noPush = true
		case a == "--web" || a == "-web":
			o.web = true
		case a == "--port" || a == "-port":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("%s 需要一个端口号", a)
			}
			i++
			n, err := strconv.Atoi(argv[i])
			if err != nil || n < 1 || n > 65535 {
				return nil, fmt.Errorf("端口号不合法")
			}
			o.port = n
		case a == "-c" || a == "--cat":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("%s 需要一个分类", a)
			}
			i++
			o.cat = argv[i]
		case a == "-s" || a == "--summary":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("%s 需要一句话描述", a)
			}
			i++
			o.summary = argv[i]
		case a == "-m" || a == "--message":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("%s 需要提交说明", a)
			}
			i++
			o.msg = argv[i]
		case a == "-w" || a == "--width":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("%s 需要一个数字", a)
			}
			i++
			n, err := strconv.Atoi(argv[i])
			if err != nil || n < 20 {
				return nil, fmt.Errorf("宽度必须是不小于 20 的数字")
			}
			o.width = n
		case a == "--dir" || a == "-d":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("%s 需要一个路径", a)
			}
			i++
			o.dir = argv[i]
		case a == "-h" || a == "--help":
			o.args = append(o.args, "help")
		case a == "-v" || a == "--version":
			o.args = append(o.args, "version")
		case strings.HasPrefix(a, "-") && a != "-":
			return nil, fmt.Errorf("未知参数 %s", a)
		default:
			o.args = append(o.args, a)
		}
	}
	return o, nil
}

func interactive(o *options) bool {
	if o.noTUI {
		return false
	}
	return term.IsTerminal(os.Stdin) && term.IsTerminal(os.Stdout)
}

func plainWidth(ov int) int {
	if ov > 0 {
		return ov
	}
	if c := os.Getenv("COLUMNS"); c != "" {
		if n, err := strconv.Atoi(c); err == nil && n >= 40 {
			return n
		}
	}
	return 100
}

// ---------- 输出 ----------

func printCats(st *store.Store) {
	w := plainWidth(0)
	fmt.Println(theme.BoldCyan.Sprint("hint") + theme.Dim.Sprint(" · 终端命令速查  ") +
		theme.Dim.Sprint(fmt.Sprintf("%d 分类 / %d 工具", len(st.Cats), st.Count())))
	fmt.Println()
	for _, c := range st.Cats {
		fmt.Println(theme.BoldCyan.Sprint("▌ "+c.Name) + theme.Dim.Sprint(fmt.Sprintf("  （%d）", len(c.Tools))))
		if c.Desc != "" {
			fmt.Println("  " + theme.Dim.Sprint(c.Desc))
		}
		for _, t := range c.Tools {
			name := width.Pad(t.Name, 16)
			fmt.Println("  " + theme.Bold.Sprint(name) + " " + truncate(t.Summary, w-22))
		}
		fmt.Println()
	}
	fmt.Println(theme.Dim.Sprint("hint <工具名> 直接查看，例如：hint nmap"))
}

func truncate(s string, w int) string {
	if w < 8 {
		w = 8
	}
	return width.Truncate(s, w)
}

func printTool(t *store.Tool, sec, w int) int {
	fmt.Println()
	if sec == render.SecAll {
		head := theme.BoldCyan.Sprint(t.Name)
		if t.Summary != "" {
			head += theme.Dim.Sprint(" — " + t.Summary)
		}
		fmt.Println(width.TruncateVisible(head, w))
		if len(t.Tags) > 0 {
			fmt.Println(width.TruncateVisible(theme.Dim.Sprint("  标签: "+strings.Join(t.Tags, " · ")), w))
		}
		fmt.Println(theme.Dim.Sprint(strings.Repeat("─", minInt(w, 80))))
	}
	for _, ln := range render.Build(t, sec, w-2) {
		fmt.Println(ln)
	}
	return 0
}

func cmdSearch(st *store.Store, kw string) int {
	hits := st.Search(kw)
	if len(hits) == 0 {
		fmt.Printf("没有找到与 %q 相关的内容\n", kw)
		return 1
	}
	for _, h := range hits {
		cat := ""
		for _, c := range st.Cats {
			if c.ID == h.Tool.Category {
				cat = c.Name
			}
		}
		fmt.Printf("%s %s%s\n", theme.Bold.Sprint(width.Pad(h.Tool.Name, 14)),
			theme.Dim.Sprint("["+cat+"] "), theme.Dim.Sprint(truncate(h.Snippet, 70)))
	}
	fmt.Printf("\n共 %d 条命中。用 hint <工具名> 查看\n", len(hits))
	return 0
}

func cmdCheck(o *options) int {
	root := o.dir
	if root == "" {
		ri, err := resolveDataRoot()
		if err != nil {
			fmt.Fprintln(os.Stderr, "hint: "+err.Error())
			return 1
		}
		root = ri.Path
	}
	findings, err := audit.Scan(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: 扫描失败: "+err.Error())
		return 1
	}
	if len(findings) == 0 {
		if !o.quiet {
			fmt.Println(theme.Green.Sprint("✓") + " 未发现疑似凭据")
		}
		return 0
	}
	if o.json {
		for _, f := range findings {
			fmt.Printf("{\"file\":%q,\"line\":%d,\"kind\":%q,\"text\":%q}\n", f.File, f.Line, f.Kind, f.Text)
		}
		return 1
	}
	for _, f := range findings {
		fmt.Printf("%s %s:%d  %s\n", theme.Red.Sprint("!"), f.File, f.Line,
			theme.Dim.Sprint(f.Kind+"  "+f.Text))
	}
	fmt.Fprintf(os.Stderr, "\n发现 %d 处疑似凭据。确认无需提交的，在该行加注释 %q 可跳过；\n"+
		"确认是纯示例的，可直接提交。\n", len(findings), "hint:allow")
	return 1
}

func cmdInit(o *options) int {
	dst := "data"
	if len(o.args) > 1 {
		dst = o.args[1]
	} else if o.dir != "" {
		dst = o.dir
	}
	abs, _ := filepath.Abs(dst)
	n, err := copySeedTo(abs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	fmt.Printf("已释放 %d 个文件到 %s\n", n, abs)
	if n == 0 {
		fmt.Println("（目录里已有数据，未覆盖）")
	}
	return 0
}

func cmdHooks(o *options) int {
	action := "install"
	if len(o.args) > 1 {
		action = o.args[1]
	}
	if action != "install" {
		fmt.Fprintln(os.Stderr, "用法: hint hooks install")
		return 2
	}
	gitDir, err := findGitDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: 当前目录不在 git 仓库里")
		return 1
	}
	hookPath := filepath.Join(gitDir, "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hookPath), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	if err := os.WriteFile(hookPath, []byte(audit.PreCommitHook), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	_ = os.Chmod(hookPath, 0o755)
	fmt.Println("已安装 pre-commit 钩子: " + hookPath)
	return 0
}

func findGitDir() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		p := filepath.Join(dir, ".git")
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			return p, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no git")
		}
		dir = parent
	}
}

func suggest(st *store.Store, name string) string {
	type cand struct {
		n string
		d int
	}
	var cands []cand
	low := strings.ToLower(name)
	for _, t := range st.Tools {
		d := levenshtein(low, strings.ToLower(t.Name))
		if strings.HasPrefix(strings.ToLower(t.Name), low[:1]) {
			d = minInt(d, 3)
		}
		cands = append(cands, cand{t.Name, d})
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].d < cands[j].d })
	if len(cands) > 0 && cands[0].d <= 4 {
		return cands[0].n
	}
	return ""
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = minInt(minInt(cur[j-1]+1, prev[j]+1), prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func printHelp() {
	fmt.Print(`hint — 终端命令速查工具（只查不跑，完全离线）

查看:
  hint                      进入交互菜单：分类 → 工具 → 详情
  hint <工具名>             直接看某个工具，例如 hint nmap
  hint <工具名> <段落>      直接定位段落：帮助 / 示例 / 笔记 / 全部
  hint list                 列出全部收录内容
  hint search <关键词>      在名称、标签、描述与正文里搜

新增内容（都不用改代码、不用重新编译）:
  hint new [工具名]         交互式新建条目：选分类 → 自动生成骨架 → 填内容
  hint new <名> -c <分类> -s "描述"    非交互模式
  hint newcat [中文名] [目录名]        新建分类
  hint --web                起网页编辑器（默认 http://127.0.0.1:7788），录入更快
  hint where                打印数据目录位置（加 -a 看完整查找顺序）
  hint move <目录>          把数据搬到别处（只复制，不删旧目录）

备份:
  hint save                 自检 + git add/commit/push 一条龙
  hint save -m "说明"       自定义提交说明
  hint save --no-push       只提交不推送
  hint export [文件.zip]    打成 zip（没配 git 时用）
  hint check                只做凭据自检
  hint hooks install        给当前 git 仓库装 pre-commit 检查

选项:
  -a, --all        三类内容一起看
  -p, --print      不走交互界面，直接打印（管道/截图友好）
  -w, --width N    指定输出宽度（默认取终端宽度，非终端时 100）
  -d, --dir PATH   临时指定数据目录
  -c, --cat ID     新建条目时指定分类
  -s, --summary S  新建条目时指定一句话描述
  -m, --message S  save 时的提交说明
      --no-push    save 时只提交不推送
      --port N     --web 的端口（默认 7788，被占用会自动往后找）
      --no-color   关闭颜色
      --json       check 时按 JSON 行输出
  -h, --help       显示本帮助
  -v, --version    显示版本

交互界面按键:
  ↑↓ / j k   移动          ↵          进入
  ← / esc    返回上层      /          搜索 / 筛选
  1 2 3 4    切换 帮助/示例/笔记/全部
  空格 / b   翻页          g / G      跳到首尾
  n / N      下一个/上一个匹配
  q          退出

数据目录（按优先级）: $HINT_HOME > ./data > 可执行文件同级 data > ~/.hint/data
数据就是 data/ 下的 markdown：加文件 = 加内容，加目录 = 加分类。
`)
}
