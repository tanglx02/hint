package store

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// LoadTool 解析单个 markdown 文件。
//
// 文件结构：
//
//	---
//	name: nmap
//	aliases: [nmap, nm]
//	tags: [扫描, 端口]
//	summary: 网络扫描与端口探测的事实标准
//	order: 10
//	---
//
//	## 帮助
//	### 目标指定
//	-p <端口范围>
//	  只扫描指定端口
//
//	## 示例
//	### 快速扫端口
//	```bash
//	nmap -sS -p 80,443 10.0.0.1
//	```
//	说明文字
//
//	## 笔记
//	自由 markdown
func LoadTool(path, catID string) (*Tool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	meta, extra, body := splitFrontmatter(strings.ReplaceAll(string(b), "\r\n", "\n"))
	t := &Tool{Path: path, Category: catID, Extra: extra}
	t.Name = meta.first("name")
	if t.Name == "" {
		base := filepath.Base(path)
		t.Name = strings.TrimSuffix(base, filepath.Ext(base))
	}
	t.Summary = meta.first("summary")
	// 别名里重复写工具名的情况很常见，去掉，别在界面上出现 "nmap (nmap, nm)"
	lowerName := strings.ToLower(t.Name)
	for _, a := range meta.list("aliases", "alias") {
		if a != "" && strings.ToLower(a) != lowerName {
			t.Aliases = append(t.Aliases, a)
		}
	}
	t.Tags = meta.list("tags", "tag")
	if n, err := strconv.Atoi(meta.first("order")); err == nil {
		t.Order = n
	}
	help, ex, notes := splitSections(body)
	t.HelpSrc, t.ExamplesSrc, t.NotesSrc = help, ex, notes
	t.HasHelp = strings.TrimSpace(help) != ""
	t.HasExamples = strings.TrimSpace(ex) != ""
	t.HasNotes = strings.TrimSpace(notes) != ""
	return t, nil
}

type metaMap map[string][]string

func (m metaMap) first(keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && len(v) > 0 {
			return v[0]
		}
	}
	return ""
}

func (m metaMap) list(keys ...string) []string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			return v
		}
	}
	return nil
}

// splitFrontmatter 解析极简 YAML 头部，支持 key: value / key: [a, b] / 短横线列表。
// 同时把程序不认识的键（含注释）原样收集到 extra，保存写回时不会丢。
func splitFrontmatter(s string) (metaMap, []string, string) {
	meta := metaMap{}
	var extra []string
	known := map[string]bool{"name": true, "aliases": true, "alias": true, "tags": true, "tag": true, "summary": true, "order": true}
	lines := strings.Split(s, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return meta, nil, s
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			end = i
			break
		}
	}
	if end < 0 {
		return meta, nil, s
	}
	curKey := ""
	curExtra := false
	for _, line := range lines[1:end] {
		t := strings.TrimSpace(line)
		if t == "" {
			continue
		}
		if strings.HasPrefix(t, "#") {
			extra = append(extra, line)
			continue
		}
		if strings.HasPrefix(t, "- ") && curKey != "" {
			if curExtra {
				extra = append(extra, line)
			} else {
				meta[curKey] = append(meta[curKey], unquote(strings.TrimSpace(t[2:])))
			}
			continue
		}
		idx := strings.Index(t, ":")
		if idx <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(t[:idx]))
		val := strings.TrimSpace(t[idx+1:])
		curKey = key
		curExtra = !known[key]
		if curExtra {
			extra = append(extra, line)
			continue
		}
		if val == "" {
			continue
		}
		if strings.HasPrefix(val, "[") {
			inner := strings.TrimSuffix(strings.TrimPrefix(val, "["), "]")
			for _, p := range strings.Split(inner, ",") {
				p = unquote(strings.TrimSpace(p))
				if p != "" {
					meta[key] = append(meta[key], p)
				}
			}
			continue
		}
		meta[key] = append(meta[key], unquote(val))
	}
	return meta, extra, strings.Join(lines[end+1:], "\n")
}

func unquote(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// splitSections 按 "## 标题" 切分正文，识别帮助 / 示例 / 笔记三类。
func splitSections(body string) (help, examples, notes string) {
	lines := strings.Split(body, "\n")
	type sec struct {
		kind  int // 0 帮助 1 示例 2 笔记 3 未识别
		title string
		lines []string
	}
	var secs []sec
	cur := sec{kind: 3}
	var head []string
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "## ") {
			secs = append(secs, cur)
			title := strings.TrimSpace(strings.TrimRight(t[3:], "#"))
			cur = sec{kind: classify(title), title: title}
			continue
		}
		if cur.kind == 3 && cur.title == "" {
			head = append(head, line)
			continue
		}
		cur.lines = append(cur.lines, line)
	}
	secs = append(secs, cur)

	var pre strings.Builder
	pre.WriteString(strings.Join(head, "\n"))
	for _, s := range secs {
		text := strings.TrimSpace(strings.Join(s.lines, "\n"))
		switch s.kind {
		case 0:
			help = text
		case 1:
			examples = text
		case 2:
			if notes != "" {
				notes += "\n"
			}
			notes += text
		case 3:
			// 未识别的二级标题：有标题就带上标题一起塞进笔记，否则当作正文前的引言
			if s.title == "" {
				continue
			}
			if notes != "" {
				notes += "\n\n"
			}
			notes += "## " + s.title + "\n\n" + text
		}
	}
	if strings.TrimSpace(pre.String()) != "" && help == "" && examples == "" && notes == "" {
		notes = strings.TrimSpace(pre.String())
	}
	return help, examples, notes
}

func classify(title string) int {
	l := strings.ToLower(title)
	switch {
	case strings.Contains(title, "帮助") || strings.Contains(title, "参数") || strings.Contains(l, "help") || strings.Contains(l, "options"):
		return 0
	case strings.Contains(title, "示例") || strings.Contains(title, "用法") || strings.Contains(title, "例子") || strings.Contains(l, "example") || strings.Contains(l, "usage"):
		return 1
	case strings.Contains(title, "笔记") || strings.Contains(title, "踩坑") || strings.Contains(title, "备注") || strings.Contains(l, "note"):
		return 2
	}
	return 3
}
