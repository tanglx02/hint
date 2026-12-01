// Package scaffold 负责把「新建条目/分类」这件手工活变成一条命令。
//
// 条目骨架来自数据目录里的 _template.md —— 用户可以自己改模板，
// 改完 hint new 生成的就是自己的风格。模板丢了也能用内置的兜底。
package scaffold

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// 占位符
const (
	phName     = "{{name}}"
	phSummary  = "{{summary}}"
	phCategory = "{{category}}"
	phDate     = "{{date}}"
)

// ID 从名字推出一个 ASCII 目录/文件名。
// 非 ASCII 名字推不出来，就用 fallback（调用方保证唯一）。
func ID(name, fallback string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		case r == '.' || r == '+' || r == '#':
			b.WriteRune(r)
			lastDash = false
		case r == ' ' || r == '-' || r == '_' || r == '/' || r == '\\':
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	s := strings.Trim(b.String(), "-.")
	if s == "" {
		return fallback
	}
	return s
}

// 内置兜底模板（数据目录里的 _template.md 不存在时用）
const fallbackTemplate = `---
name: {{name}}
aliases: []
tags: []
summary: {{summary}}
order: 100
---

## 帮助

### 常用参数

-h
  参数名顶格写，说明缩进两个空格。可以分多行。

## 示例

### 基本用法

~~~bash
{{name}} -h
~~~

这条命令干什么，写在这里。

## 笔记

- 踩过的坑、经验、组合用法，随便写。
`

// Template 返回条目骨架。优先用 data/_template.md。
func Template(dataRoot, name, summary, category string) string {
	src := fallbackTemplate
	if b, err := os.ReadFile(filepath.Join(dataRoot, "_template.md")); err == nil && len(b) > 0 {
		src = string(b)
	}
	// 模板本身别带 BOM / CRLF
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.ReplaceAll(src, "\r\n", "\n")

	out := strings.NewReplacer(
		phName, name,
		phSummary, summary,
		phCategory, category,
		phDate, time.Now().Format("2006-01-02"),
	).Replace(src)

	// 没填描述就把那一行删掉，别留下 `summary: ` 这种半截
	if strings.TrimSpace(summary) == "" {
		var kept []string
		for _, ln := range strings.Split(out, "\n") {
			if strings.HasPrefix(strings.TrimSpace(ln), "summary:") && strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(ln), "summary:")) == "" {
				continue
			}
			kept = append(kept, ln)
		}
		out = strings.Join(kept, "\n")
	}
	if !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return out
}

// NextID 在已占用的名字里找一个不冲突的编号名，比如 cat1 / cat2。
func NextID(prefix string, used map[string]bool) string {
	for i := 1; i < 1000; i++ {
		cand := prefix + strconv.Itoa(i)
		if !used[cand] {
			return cand
		}
	}
	return prefix + "x"
}
