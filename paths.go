package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"hint/internal/store"
)

// 数据目录查找：HINT_HOME > ./data > 可执行文件同级 data > ~/.hint/data
func resolveDataRoot() (string, error) {
	if v := os.Getenv("HINT_HOME"); v != "" {
		return v, nil
	}
	if cwd, err := os.Getwd(); err == nil {
		p := filepath.Join(cwd, "data")
		if isDataDir(p) {
			return p, nil
		}
	}
	if exe, err := os.Executable(); err == nil {
		p := filepath.Join(filepath.Dir(exe), "data")
		if isDataDir(p) {
			return p, nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	p := filepath.Join(home, ".hint", "data")
	if isDataDir(p) {
		return p, nil
	}
	// 干净机器：释放内置样例数据，保证单独一个二进制也能直接跑
	if err := extractSeed(p); err != nil {
		return "", err
	}
	return p, nil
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
