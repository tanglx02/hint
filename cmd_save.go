package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"hint/internal/audit"
	"hint/internal/theme"
)

// 关于 os/exec 的边界说明（对应需求书 C1「绝不让工具能执行命令」）：
//
// 这里只调用 git，且子命令是写死的三个：add / commit / push。
// 参数以 argv 数组传给 git，不经过 shell，不做任何拼接，
// 因此不存在「笔记内容被当成命令执行」的可能。
// 除了这一处（和 export 用的纯 Go 压缩），程序没有任何执行外部程序的代码。

func gitRun(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdin = os.Stdin
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return strings.TrimSpace(out.String()), err
}

// findRepoRoot 从数据目录往上找 .git。
func findRepoRoot(root string) string {
	dir, err := filepath.Abs(root)
	if err != nil {
		return ""
	}
	for {
		if st, err := os.Stat(filepath.Join(dir, ".git")); err == nil && st.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// ---------- hint save ----------

func cmdSave(o *options, root string) int {
	repo := findRepoRoot(root)
	if repo == "" {
		fmt.Fprintln(os.Stderr, "hint: 当前目录不在 git 仓库里，没法提交。")
		fmt.Fprintln(os.Stderr, "      初始化：git init && hint hooks install")
		fmt.Fprintln(os.Stderr, "      或者只备份一个 zip：hint export")
		return 1
	}

	// 提交前先自检，别把凭据推到远端
	findings, err := audit.Scan(root)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: 自检失败: "+err.Error())
		return 1
	}
	if len(findings) > 0 {
		fmt.Fprintln(os.Stderr, theme.Red.Sprint("提交被拦下：数据里有疑似凭据"))
		for _, f := range findings {
			fmt.Fprintf(os.Stderr, "  %s:%d  %s\n", f.File, f.Line, f.Kind)
		}
		fmt.Fprintln(os.Stderr, theme.Dim.Sprint("\n确认是示例的，在该行加注释 hint:allow；真要跳过就用 git commit --no-verify"))
		return 1
	}

	if out, err := gitRun(repo, "add", "-A"); err != nil {
		fmt.Fprintln(os.Stderr, "hint: git add 失败: "+out)
		return 1
	}
	out, err := gitRun(repo, "status", "--porcelain")
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: git status 失败: "+out)
		return 1
	}
	if strings.TrimSpace(out) == "" {
		fmt.Println(theme.Dim.Sprint("· 没有改动，不用提交"))
	} else {
		n := len(strings.Split(strings.TrimSpace(out), "\n"))
		msg := o.msg
		if msg == "" {
			msg = "hint: 更新数据 " + time.Now().Format("2006-01-02 15:04")
		}
		cout, err := gitRun(repo, "commit", "-m", msg)
		if err != nil {
			fmt.Fprintln(os.Stderr, "hint: git commit 失败:\n"+cout)
			return 1
		}
		fmt.Printf("%s 已提交 %s\n", theme.Green.Sprint("✓"),
			theme.Dim.Sprint(fmt.Sprintf("%d 个文件 · %s", n, msg)))
	}

	if o.noPush {
		return 0
	}
	remotes, _ := gitRun(repo, "remote")
	if strings.TrimSpace(remotes) == "" {
		fmt.Println(theme.Dim.Sprint("\n还没配置远端。想备份到 gitee/github："))
		fmt.Println(theme.Cyan.Sprint(`  git remote add origin https://gitee.com/<你>/hint-data.git && hint save`))
		return 0
	}
	pout, err := gitRun(repo, "push")
	if err != nil {
		if strings.Contains(pout, "no upstream") || strings.Contains(pout, "has no upstream branch") {
			pout, err = gitRun(repo, "push", "-u", "origin", "HEAD")
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, theme.Yellow.Sprint("推送没成功，但本地已经提交了："))
		fmt.Fprintln(os.Stderr, pout)
		return 1
	}
	fmt.Printf("%s 已推送到远端\n", theme.Green.Sprint("✓"))
	return 0
}

// ---------- hint export ----------

func cmdExport(o *options, root string) int {
	target := ""
	if len(o.args) > 1 {
		target = o.args[1]
	}
	if target == "" {
		target = fmt.Sprintf("hint-backup-%s.zip", time.Now().Format("20060102-1504"))
	}
	if !strings.HasSuffix(strings.ToLower(target), ".zip") {
		target += ".zip"
	}
	abs, _ := filepath.Abs(target)
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}

	f, err := os.Create(abs)
	if err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	defer f.Close()
	zw := zip.NewWriter(f)

	count := 0
	walkErr := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		name := info.Name()
		if info.IsDir() {
			if strings.HasPrefix(name, ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(name, ".") || !isDataFile(name) {
			return nil
		}
		rel, err := filepath.Rel(filepath.Dir(root), path)
		if err != nil {
			return nil
		}
		hdr := &zip.FileHeader{Name: filepath.ToSlash(rel), Method: zip.Deflate}
		hdr.SetModTime(info.ModTime())
		fw, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		src, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer src.Close()
		if _, err := io.Copy(fw, src); err != nil {
			return err
		}
		count++
		return nil
	})
	if walkErr != nil {
		fmt.Fprintln(os.Stderr, "hint: 打包失败: "+walkErr.Error())
		return 1
	}
	if err := zw.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	st, _ := os.Stat(abs)
	size := int64(0)
	if st != nil {
		size = st.Size()
	}
	fmt.Printf("%s 已打包 %d 个文件 → %s（%s）\n", theme.Green.Sprint("✓"), count, abs, humanSize(size))
	fmt.Println(theme.Dim.Sprint("  解压到任意目录的上一层，就是一份完整的数据目录（含 data/ 前缀）。"))
	return 0
}

func isDataFile(name string) bool {
	l := strings.ToLower(name)
	return strings.HasSuffix(l, ".md") || strings.HasSuffix(l, ".json") || strings.HasSuffix(l, ".txt")
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}
