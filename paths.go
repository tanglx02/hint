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
	Label  string
	Path   string
	Exists bool // 这个位置有没有现成的数据
	Chosen bool // 最终是不是用了它
	Env    bool // 是不是环境变量项
	Note   string
}

func resolveDataRoot() (*Root, error) {
	var chain []Candidate
	probe := func(label, path string) int {
		chain = append(chain, Candidate{Label: label, Path: path, Exists: isDataDir(path)})
		return len(chain) - 1
	}

	home, herr := os.UserHomeDir()
	homeDir := ""
	if herr == nil {
		homeDir = filepath.Join(home, ".hint", "data")
	}

	hintHome := os.Getenv("HINT_HOME")
	if hintHome != "" {
		if a, err := filepath.Abs(hintHome); err == nil {
			hintHome = a
		}
	}

	// 按优先级把四个位置都摆出来（都探一遍，才能告诉用户"别处也有一份"）
	homeIdx, hintIdx := -1, -1
	if hintHome != "" {
		hintIdx = probe("HINT_HOME", hintHome)
	} else {
		chain = append(chain, Candidate{Label: "HINT_HOME", Path: "（未设置）", Env: true})
	}
	if cwd, err := os.Getwd(); err == nil {
		probe("./data", filepath.Join(cwd, "data"))
	}
	if exe, err := os.Executable(); err == nil {
		probe("<exe 同级>/data", filepath.Join(filepath.Dir(exe), "data"))
	}
	if homeDir != "" {
		homeIdx = probe("~/.hint/data", homeDir)
	}

	pick := -1
	for i, c := range chain {
		if c.Exists {
			pick = i
			break
		}
	}

	r := &Root{}
	if pick < 0 {
		// 一个都没有：按优先级释放内置样例（设了 HINT_HOME 就放那儿，否则用户目录）
		target, idx := "", -1
		switch {
		case hintIdx >= 0:
			target, idx = chain[hintIdx].Path, hintIdx
		case homeIdx >= 0:
			target, idx = chain[homeIdx].Path, homeIdx
		default:
			return nil, fmt.Errorf("找不到可以存放数据的位置，请设 HINT_HOME")
		}
		if err := extractSeed(target); err != nil {
			return nil, err
		}
		chain[idx].Exists = true
		chain[idx].Note = "刚释放内置样例"
		pick = idx
		r.Fresh = true
	}

	chain[pick].Chosen = true
	for i := range chain {
		if i != pick && chain[i].Exists {
			chain[i].Note = "也存在，但优先级更低"
		}
	}
	r.Path = chain[pick].Path
	r.From = chain[pick].Label
	r.Chain = chain
	return r, nil
}

// printRootChain 解释「为什么用的是这个目录」。
func printRootChain(r *Root) {
	fmt.Println(theme.Bold.Sprint(r.Path))
	fmt.Println(theme.Dim.Sprint("来源: " + r.From))
	if r.Fresh {
		fmt.Println(theme.Yellow.Sprint("这个目录是刚创建的（原来一个数据目录都没找到）。"))
		fmt.Println(theme.Dim.Sprint("想让它待在别处：hint move <目标目录>，再按提示设 HINT_HOME。"))
	}
	fmt.Println()
	fmt.Println(theme.Dim.Sprint("查找顺序（先命中先用）:"))
	for _, c := range r.Chain {
		mark := theme.Dim.Sprint("·")
		if c.Chosen {
			mark = theme.Green.Sprint("✓")
		}
		line := width.Pad(c.Label, 20) + theme.Dim.Sprint(c.Path)
		if c.Note != "" {
			line += "  " + theme.Dim.Sprint(c.Note)
		}
		fmt.Printf("  %s %s\n", mark, line)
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
