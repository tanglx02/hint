package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"hint/internal/store"
	"hint/internal/theme"
	"hint/internal/width"
)

// 数据目录查找顺序（先命中先用）：
//
//	1. $HINT_HOME          显式钉死，指向哪就用哪（不存在就释放内置样例）
//	2. ./data              当前目录下有就用它 —— 在仓库里运行永远命中这条
//	3. <exe 同级>/data     把 exe 和 data 放一起，拷到哪都能用
//	4. ~/.hint/data        都没有时的兜底（会新建）
//
// 第 4 条是「单独一个 exe 也能跑」的保证，但它会把数据放到用户目录里，
// 所以命中它的时候一定要提示 —— 否则用户会以为数据在仓库里。

// Root 是最终选中的数据目录，连同「怎么选中的」一起带出来，方便 hint where 解释。
type Root struct {
	Path  string
	From  string
	Fresh bool // 是不是刚刚才把内置样例释放出来
	Chain []Candidate
}

// Candidate 是查找链上的一站。
type Candidate struct {
	Label string
	Path  string
	Hit   bool
	Note  string
	Env   bool // 是不是环境变量项
}

func resolveDataRoot() (*Root, error) {
	r := &Root{}

	// 1. HINT_HOME
	if v := os.Getenv("HINT_HOME"); v != "" {
		abs := v
		if a, err := filepath.Abs(v); err == nil {
			abs = a
		}
		if !isDataDir(abs) {
			if err := extractSeed(abs); err != nil {
				return nil, fmt.Errorf("HINT_HOME 指向的目录不存在，且无法释放样例数据: %w", err)
			}
			r.Fresh = true
		}
		r.Chain = append(r.Chain, Candidate{Label: "HINT_HOME", Path: abs, Hit: true, Env: true})
		r.Path, r.From = abs, "HINT_HOME"
		return r, nil
	}
	r.Chain = append(r.Chain, Candidate{Label: "HINT_HOME", Path: "（未设置）", Env: true})

	// 2. 当前目录
	if cwd, err := os.Getwd(); err == nil {
		p := filepath.Join(cwd, "data")
		hit := isDataDir(p)
		r.Chain = append(r.Chain, Candidate{Label: "./data", Path: p, Hit: hit})
		if hit {
			r.Path, r.From = p, "./data"
			return r, nil
		}
	}

	// 3. 可执行文件同级
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "data")
		hit := isDataDir(p)
		r.Chain = append(r.Chain, Candidate{Label: "<exe 同级>/data", Path: p, Hit: hit})
		if hit {
			r.Path, r.From = p, "<exe 同级>/data"
			return r, nil
		}
	}

	// 4. 用户目录兜底
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	p := filepath.Join(home, ".hint", "data")
	if isDataDir(p) {
		r.Chain = append(r.Chain, Candidate{Label: "~/.hint/data", Path: p, Hit: true})
		r.Path, r.From = p, "~/.hint/data"
		return r, nil
	}
	if err := extractSeed(p); err != nil {
		return nil, err
	}
	r.Chain = append(r.Chain, Candidate{Label: "~/.hint/data", Path: p, Hit: true, Note: "刚释放内置样例"})
	r.Path, r.From, r.Fresh = p, "~/.hint/data（新建）", true
	return r, nil
}

// printRootChain 解释「为什么用的是这个目录」。
func printRootChain(r *Root) {
	fmt.Printf("%s\n", theme.Bold.Sprint(r.Path))
	fmt.Printf("%s\n", theme.Dim.Sprint("来源: "+r.From))
	if r.Fresh {
		fmt.Println(theme.Yellow.Sprint("这个目录是刚创建的（没找到现成的数据目录）。"))
		fmt.Println(theme.Dim.Sprint("想让数据待在别处：hint move <目标目录>，再按提示设 HINT_HOME。"))
	}
	fmt.Println()
	fmt.Println(theme.Dim.Sprint("查找顺序（先命中先用）:"))
	for _, c := range r.Chain {
		mark := theme.Dim.Sprint("·")
		if c.Hit {
			mark = theme.Green.Sprint("✓")
		}
		note := ""
		if c.Note != "" {
			note = "  " + c.Note
		}
		fmt.Printf("  %s %s %s%s\n", mark, width.Pad(c.Label, 20), theme.Dim.Sprint(c.Path), theme.Dim.Sprint(note))
	}
	fmt.Println()
	fmt.Printf("  %s 在仓库目录里运行（./data 优先），或 %s 钉死到固定位置\n",
		theme.Dim.Sprint("提示:"), theme.Cyan.Sprint("setx HINT_HOME <目录>"))
}

func isDataDir(p string) bool {
	if st, err := os.Stat(filepath.Join(p, "categories.json")); err == nil && !st.IsDir() {
		return true
	}
	entries, err := os.ReadDir(p)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			return true
		}
	}
	return false
}

// extractSeed 把内置的 data/ 写到磁盘。
func extractSeed(dst string) error {
	return fs.WalkDir(seedFS, "data", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(path, "data")
		rel = strings.TrimPrefix(rel, "/")
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := seedFS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
}

// copySeedTo 把内置数据释放到指定目录（hint init 用）。
func copySeedTo(dst string) (int, error) {
	n := 0
	err := fs.WalkDir(seedFS, "data", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if !strings.HasSuffix(path, ".md") && !strings.HasSuffix(path, ".json") {
			return nil
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(path, "data"), "/")
		target := filepath.Join(dst, filepath.FromSlash(rel))
		if _, err := os.Stat(target); err == nil {
			return nil // 不覆盖已有文件
		}
		b, err := seedFS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, b, 0o644); err != nil {
			return err
		}
		n++
		return nil
	})
	return n, err
}

func loadStore(root string) (*store.Store, error) {
	return store.Load(root)
}
