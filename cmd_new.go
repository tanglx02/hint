package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"hint/internal/scaffold"
	"hint/internal/store"
	"hint/internal/theme"
	"hint/internal/width"
)

// ---------- hint new ----------

func cmdNew(o *options, root string, st *store.Store) int {
	in := bufio.NewReader(os.Stdin)
	ttyIn := stdinIsTTY()

	name := ""
	if len(o.args) > 1 {
		name = strings.TrimSpace(o.args[1])
	}
	if name == "" {
		if !ttyIn {
			fmt.Fprintln(os.Stderr, "用法: hint new <工具名> [-c 分类id] [-s \"一句话描述\"]")
			return 2
		}
		v, ok := ask(in, "工具名（例：sqlmap）: ", "")
		if !ok {
			fmt.Fprintln(os.Stderr, "hint: 没读到输入。非交互模式下请用：hint new <工具名> -c <分类id>")
			return 2
		}
		name = v
	}
	if name == "" {
		fmt.Fprintln(os.Stderr, "hint: 工具名不能为空")
		return 2
	}
	name = strings.ReplaceAll(name, " ", "-")

	summary := o.summary
	if summary == "" && ttyIn && len(o.args) <= 1 {
		summary, _ = ask(in, "一句话描述（可空，回车跳过）: ", "")
	}

	catID := ""
	switch {
	case o.cat != "":
		id, ok := resolveCategory(st, o.cat)
		if !ok {
			fmt.Fprintf(os.Stderr, "hint: 没有分类 %q。现有分类：%s\n", o.cat, categoryList(st))
			fmt.Fprintln(os.Stderr, "      新建分类用 hint newcat <中文名>")
			return 2
		}
		catID = id
	case ttyIn:
		id, code := pickCategory(in, root, st)
		if code != 0 {
			return code
		}
		catID = id
	default:
		fmt.Fprintln(os.Stderr, "hint: 非交互模式下必须指定分类，例如：hint new sqlmap -c vulnscan")
		fmt.Fprintf(os.Stderr, "      现有分类：%s\n", categoryList(st))
		return 2
	}

	if old := st.Find(name); old != nil {
		fmt.Fprintf(os.Stderr, "hint: %q 已经收录了（%s）\n", name, relOrAbs(root, old.Path))
		fmt.Fprintln(os.Stderr, "      想改内容直接编辑那个文件")
		return 1
	}

	dir := filepath.Join(root, catID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	path := filepath.Join(dir, scaffold.ID(name, "tool")+".md")
	if _, err := os.Stat(path); err == nil {
		fmt.Fprintf(os.Stderr, "hint: 文件已存在 %s\n", path)
		return 1
	}
	if err := os.WriteFile(path, []byte(scaffold.Template(root, name, summary, catID)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}

	catName := catID
	for _, c := range st.AllCats {
		if c.ID == catID {
			catName = c.Name
		}
	}
	fmt.Println()
	fmt.Printf("%s 已创建 %s  %s\n", theme.Green.Sprint("✓"), theme.Bold.Sprint(name),
		theme.Dim.Sprint("（分类："+catName+"）"))
	fmt.Printf("  文件  %s\n", relOrAbs(root, path))
	fmt.Println()
	fmt.Println(theme.Dim.Sprint("  下一步："))
	fmt.Printf("    写内容   %s\n", theme.Cyan.Sprint(editorHint(path)))
	fmt.Printf("    看效果   %s\n", theme.Cyan.Sprint("hint "+name))
	fmt.Printf("    备份     %s\n", theme.Cyan.Sprint("hint save"))
	fmt.Println()
	fmt.Println(theme.Dim.Sprint("  帮助节写「参数 + 换行缩进两格的说明」就会自动排成两栏；三节都可以先留空。"))
	return 0
}

// pickCategory 交互式选分类，返回分类 id。code 非 0 表示放弃。
func pickCategory(in *bufio.Reader, root string, st *store.Store) (string, int) {
	if len(st.AllCats) == 0 {
		fmt.Println(theme.Dim.Sprint("还没有任何分类，先建一个。"))
		return newCategoryFlow(in, root, st)
	}
	fmt.Println()
	fmt.Println(theme.Bold.Sprint("选择分类") + theme.Dim.Sprint("（直接回车 = 1）"))
	for i, c := range st.AllCats {
		note := c.ID
		if len(c.Tools) == 0 {
			note += " · 空"
		}
		fmt.Printf("  %s %s %s\n", theme.Cyan.Sprint(fmt.Sprintf("%d)", i+1)), width.Pad(c.Name, 16), theme.Dim.Sprint(note))
	}
	fmt.Printf("  %s %s\n", theme.Cyan.Sprint("n)"), "新建分类")

	for {
		v, ok := ask(in, theme.Dim.Sprint("编号或分类名: "), "1")
		if !ok {
			fmt.Fprintln(os.Stderr, "hint: 没读到输入。非交互模式下请用 -c 指定分类")
			return "", 2
		}
		if v == "n" || v == "N" || v == "新" || v == "new" {
			return newCategoryFlow(in, root, st)
		}
		if n, err := strconv.Atoi(v); err == nil {
			if n >= 1 && n <= len(st.AllCats) {
				return st.AllCats[n-1].ID, 0
			}
			fmt.Println("  没有这个编号")
			continue
		}
		if id, ok := resolveCategory(st, v); ok {
			return id, 0
		}
		fmt.Println("  没有这个分类，输编号，或 n 新建")
	}
}

// newCategoryFlow 交互式建分类，返回新分类 id。
func newCategoryFlow(in *bufio.Reader, root string, st *store.Store) (string, int) {
	name, ok := ask(in, "新分类中文名（例：云原生）: ", "")
	if !ok {
		fmt.Fprintln(os.Stderr, "hint: 没读到输入。非交互模式下请用：hint newcat <中文名> [目录名]")
		return "", 2
	}
	if name == "" {
		fmt.Fprintln(os.Stderr, "hint: 分类名不能为空")
		return "", 2
	}
	used := usedIDs(st)
	defID := scaffold.ID(name, scaffold.NextID("cat", used))
	v, _ := ask(in, "目录名（ASCII，回车用 "+defID+"）: ", defID)
	id := scaffold.ID(v, defID)
	if id == "" {
		id = defID
	}
	desc, _ := ask(in, "一句话说明（可空）: ", "")
	return createCategory(root, id, name, desc)
}

// ---------- hint newcat ----------

func cmdNewCat(o *options, root string, st *store.Store) int {
	in := bufio.NewReader(os.Stdin)
	ttyIn := stdinIsTTY()

	name := ""
	if len(o.args) > 1 {
		name = strings.TrimSpace(o.args[1])
	}
	if name == "" {
		if !ttyIn {
			fmt.Fprintln(os.Stderr, "用法: hint newcat <中文名> [目录名] [-s \"一句话说明\"]")
			return 2
		}
		v, ok := ask(in, "分类中文名（例：云原生）: ", "")
		if !ok {
			fmt.Fprintln(os.Stderr, "hint: 没读到输入。非交互模式下请用：hint newcat <中文名> [目录名]")
			return 2
		}
		name = v
	}
	if name == "" {
		fmt.Fprintln(os.Stderr, "hint: 分类名不能为空")
		return 2
	}
	for _, c := range st.AllCats {
		if c.Name == name {
			fmt.Fprintf(os.Stderr, "hint: 分类 %q 已经存在（目录 %s）\n", name, c.ID)
			return 1
		}
	}

	used := usedIDs(st)
	defID := scaffold.ID(name, scaffold.NextID("cat", used))
	id := defID
	switch {
	case len(o.args) > 2:
		id = scaffold.ID(o.args[2], defID)
	case ttyIn && len(o.args) == 1:
		v, _ := ask(in, "目录名（ASCII，回车用 "+defID+"）: ", defID)
		id = scaffold.ID(v, defID)
	}
	if id == "" || used[id] {
		id = scaffold.ID(name, scaffold.NextID("cat-", used))
		if id == "" || used[id] {
			id = scaffold.NextID("cat", used)
		}
	}

	desc := o.summary
	if desc == "" && ttyIn && len(o.args) == 1 {
		desc, _ = ask(in, "一句话说明（可空）: ", "")
	}

	if _, code := createCategory(root, id, name, desc); code != 0 {
		return code
	}
	fmt.Println()
	fmt.Println(theme.Dim.Sprint("  目录名用 ASCII 是为了避开 Windows 控制台的 GBK 坑，中文名存在 categories.json 里。"))
	fmt.Printf("  接下来：%s 就能往里加内容了\n", theme.Cyan.Sprint("hint new <工具名>"))
	return 0
}

// createCategory 建目录 + 登记到 categories.json。
func createCategory(root, id, name, desc string) (string, int) {
	created, err := store.AddCategory(root, id, name, desc)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return "", 1
	}
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return "", 1
	}
	if created {
		fmt.Printf("%s 已新建分类 %s → %s\n", theme.Green.Sprint("✓"),
			theme.Bold.Sprint(name), relOrAbs(root, dir))
	} else {
		fmt.Printf("%s 分类已存在，直接用 %s\n", theme.Yellow.Sprint("·"), relOrAbs(root, dir))
	}
	return id, 0
}

// ---------- 小工具 ----------

// ask 读一行输入。ok=false 表示没读到东西（EOF / 重定向），调用方应当放弃交互。
func ask(in *bufio.Reader, label, def string) (string, bool) {
	fmt.Print(label)
	line, err := in.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return "", false
	}
	v := strings.TrimSpace(line)
	if v == "" {
		return def, true
	}
	return v, true
}

// stdinIsTTY 只判断「有没有可能交互」：字符设备就算。
// 真遇到 EOF 由 ask 兜底，所以重定向/管道进来的输入不会卡死。
func stdinIsTTY() bool {
	st, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
}

func usedIDs(st *store.Store) map[string]bool {
	used := map[string]bool{}
	for _, c := range st.AllCats {
		used[c.ID] = true
	}
	return used
}

// resolveCategory 按 id 或中文名找分类。
func resolveCategory(st *store.Store, want string) (string, bool) {
	want = strings.ToLower(strings.TrimSpace(want))
	for _, c := range st.AllCats {
		if strings.ToLower(c.ID) == want || strings.ToLower(c.Name) == want {
			return c.ID, true
		}
	}
	for _, c := range st.AllCats {
		if strings.Contains(strings.ToLower(c.Name), want) {
			return c.ID, true
		}
	}
	return "", false
}

func categoryList(st *store.Store) string {
	var parts []string
	for _, c := range st.AllCats {
		parts = append(parts, c.ID+"("+c.Name+")")
	}
	if len(parts) == 0 {
		return "（还没有分类，用 hint newcat 建一个）"
	}
	return strings.Join(parts, "  ")
}

func editorHint(path string) string {
	switch runtime.GOOS {
	case "windows":
		return `notepad "` + path + `"`
	case "darwin":
		return `open -e "` + path + `"`
	}
	if e := os.Getenv("EDITOR"); e != "" {
		return e + ` "` + path + `"`
	}
	return `nano "` + path + `"`
}

// relOrAbs 在数据目录下就显示 data/xxx 这种短路径。
func relOrAbs(root, p string) string {
	if rel, err := filepath.Rel(filepath.Dir(root), p); err == nil && !strings.HasPrefix(rel, "..") {
		return filepath.ToSlash(rel)
	}
	return p
}
