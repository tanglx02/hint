package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"hint/internal/theme"
)

// hint move <目标目录>
//
// 数据目录落在用户目录里（~/.hint/data）时，用它搬到别处。
// 只复制，不删除 —— 删旧目录这件事交给人确认，不给工具这个权力。
func cmdMove(o *options, root string) int {
	if len(o.args) < 2 {
		fmt.Fprintln(os.Stderr, "用法: hint move <目标目录>")
		fmt.Fprintln(os.Stderr, "      例: hint move D:\\hint-data")
		fmt.Fprintf(os.Stderr, "      当前数据目录: %s\n", root)
		return 2
	}
	dst, err := filepath.Abs(o.args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	src, err := filepath.Abs(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	if src == dst {
		fmt.Fprintln(os.Stderr, "hint: 目标就是当前目录，不用搬")
		return 2
	}
	if within(src, dst) || within(dst, src) {
		fmt.Fprintln(os.Stderr, "hint: 目标目录不能是当前目录的子目录，也不能反过来")
		return 2
	}

	n, err := copyTree(src, dst)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: 复制失败: "+err.Error())
		return 1
	}
	fmt.Printf("%s 已复制 %d 个文件\n", theme.Green.Sprint("✓"), n)
	fmt.Printf("  从  %s\n", src)
	fmt.Printf("  到  %s\n", dst)
	fmt.Println()
	fmt.Println(theme.Bold.Sprint("让它以后都用这份："))
	if runtime.GOOS == "windows" {
		fmt.Printf("  %s\n", theme.Cyan.Sprint(`setx HINT_HOME "`+dst+`"`))
		fmt.Println(theme.Dim.Sprint("  （新开一个终端生效；或者直接在 data 的上一级目录里用）"))
	} else {
		fmt.Printf("  %s\n", theme.Cyan.Sprint(`export HINT_HOME="`+dst+`"`))
		fmt.Println(theme.Dim.Sprint("  （写进 ~/.bashrc 或 ~/.zshrc）"))
	}
	fmt.Println()
	fmt.Println(theme.Dim.Sprint("确认新目录里的内容没问题后，旧目录可以自己删掉："))
	fmt.Printf("  %s\n", theme.DimItalic.Sprint(filepath.Dir(src)))
	fmt.Println(theme.Dim.Sprint("（工具不会替你删 —— 数据这事不该由程序动手）"))
	return 0
}

// within 判断 child 是否在 parent 里面。
func within(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil {
		return false
	}
	return rel != "." && !strings.HasPrefix(rel, "..")
}

// copyTree 递归复制目录，返回复制的文件数。
func copyTree(src, dst string) (int, error) {
	count := 0
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		// 跳过 .git 之类的隐藏目录
		if info.IsDir() && strings.HasPrefix(info.Name(), ".") {
			return filepath.SkipDir
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := copyFile(path, target); err != nil {
			return err
		}
		count++
		return nil
	})
	return count, err
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
