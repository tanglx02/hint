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
		name = ask(in, "工具名（例：sqlmap）: ", "")
	}
	if name == "" {
		fmt.Fprintln(os.Stderr, "hint: 工具名不能为空")
		return 2
	}
	name = strings.ReplaceAll(name, " ", "-")

	summary := o.summary
	if summary == "" && ttyIn && len(o.args) <= 1 {
		summary = ask(in, "一句话描述（可空，回车跳过）: ", "")
	}

	// 选分类
	catID := ""
	if o.cat != "" {
		id, ok := resolveCategory(st, o.cat)
		if !ok {
			fmt.Fprintf(os.Stderr, "hint: 没有分类 %q。现有分类：%s\n", o.cat, categoryList(st))
			fmt.Fprintln(os.Stderr, "      新建分类用 hint newcat <中文名>，或直接写目录名")
			return 2
		}
		catID = id
	} else if ttyIn {
		id, code := pickCategory(in, root, st)
		if code != 0 {
			return code
		}
		catID = id
	} else {
		fmt.Fprintln(os.Stderr, "hint: 非交互模式下必须指定分类，例如 hint new sqlmap -c vulnscan")
		return 2
	}

	// 写文件
	dir := filepath.Join(root, catID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	base := scaffold.ID(name, "tool")
	path := filepath.Join(dir, base+".md")
	if st.Find(name) != nil {
		old := st.Find(name)
		fmt.Fprintf(os.Stderr, "hint: %q 已经收录了（%s）\n", name, relOrAbs(root, old.Path))
		fmt.Fprintln(os.Stderr, "      想改内容直接编辑那个文件")
		return 1
	}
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
	fmt.Printf("  文件  %s\n", path)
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
		fmt.Println(theme.Dim.Sprint("当前还没有分类，先建一个。"))
		return newCategoryFlow(in, root, st)
	}
	fmt.Println()
	fmt.Println(theme.Bold.Sprint("选择分类") + theme.Dim.Sprint("（直接回车 = 1）"))
	for i, c := range st.AllCats {
		fmt.Printf("  %s %-14s %s\n", theme.Cyan.Sprint(fmt.Sprintf("%d)", i+1)),
			c.Name, theme.Dim.Sprint(c.ID))
	}
	fmt.Printf("  %s %s\n", theme.Cyan.Sprint("n)"), "新建分类")

	for {
		v := ask(in, theme.Dim.Sprint("编号或分类名: "), "1")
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
		fmt.Println("  没有这个分类，输编号或 n 新建")
	}
}

// newCategoryFlow 交互式建分类，返回新分类 id。
func newCategoryFlow(in *bufio.Reader, root string, st *store.Store) (string, int) {
	name := ask(in, "新分类中文名（例：云原生）: ", "")
	if name == "" {
		fmt.Fprintln(os.Stderr, "hint: 分类名不能为空")
		return "", 1
	}
	used := map[string]bool{}
	for _, c := range st.AllCats {
		used[c.ID] = true
	}
	defID := scaffold.NextID("cat", used)
	id := ask(in, "目录名（ASCII，回车用 "+defID+"）: ", defID)
	id = scaffold.ID(id, defID)
	if id == "" {
		id = defID
	}
	desc := ask(in, "一句话说明（可空）: ", "")
	return createCategory(root, id, name, desc)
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
			fmt.Fprintln(os.Stderr, "用法: hint newcat <中文名> [目录名]")
			return 2
		}
		name = ask(in, "分类中文名（例：云原生）: ", "")
	}
	if name == "" {
		fmt.Fprintln(os.Stderr, "hint: 分类名不能为空")
		return 2
	}

	used := map[string]bool{}
	for _, c := range st.AllCats {
		used[c.ID] = true
		if c.Name == name {
			fmt.Fprintf(os.Stderr, "hint: 分类 %q 已经存在（目录 %s）\n", name, c.ID)
			return 1
		}
	}
	defID := scaffold.ID(name, scaffold.NextID("cat", used))
	id := defID
	fromArgs := len(o.args) > 2
	if fromArgs {
		id = scaffold.ID(o.args[2], defID)
	} else if ttyIn && len(o.args) == 1 {
		id = ask(in, "目录名（ASCII，回车用 "+defID+"）: ", defID)
		id = scaffold.ID(id, defID)
	}
	if id == "" {
		id = scaffold.ID(name, scaffold.NextID("cat", used))
	}
	for used[id] {
		id = scaffold.NextID(id+"-", used)
	}

	desc := o.summary
	if desc == "" && ttyIn && !fromArgs && len(o.args) == 1 {
		desc = ask(in, "一句话说明（可空）: ", "")
	}
	if _, code := createCategory(root, id, name, desc); code != 0 {
		return code
	}
	fmt.Println()
	fmt.Println(theme.Dim.Sprint("  目录名用 ASCII 是为了避开 Windows 控制台的 GBK 坑，中文名存在 categories.json 里。"))
	fmt.Printf("  接下来：%s 就能往里加内容了\n", theme.Cyan.Sprint("hint new <工具名>"))
	return 0
}

// ---------- 小工具 ----------

func ask(in *bufio.Reader, label, def string) string {
	fmt.Print(label)
	line, err := in.ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		return def
	}
	v := strings.TrimSpace(line)
	if v == "" {
		return def
	}
	return v
}

func stdinIsTTY() bool {
	st, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return st.Mode()&os.ModeCharDevice != 0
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
