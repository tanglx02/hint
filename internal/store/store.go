// Package store 负责数据目录的加载：分类配置 + 每个工具一个 markdown 文件。
//
// 目录约定（目录名一律 ASCII，中文名放配置里，规避 Windows GBK 代码页问题）：
//
//	data/categories.json     分类定义（可选，缺失时按目录自动推断）
//	data/<cat-id>/<tool>.md  工具条目
//	data/<cat-id>/category.json  单个分类的自描述（可选）
//	data/*.md                直接放在根下的条目归入「未分类」
package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Category 是一个分类。
type Category struct {
	ID    string
	Name  string
	Desc  string
	Order int
	Tools []*Tool
}

// Tool 是一个工具条目。
type Tool struct {
	Name     string
	Summary  string
	Category string
	Aliases  []string
	Tags     []string
	Order    int
	Path     string
	// Extra 是 frontmatter 里程序不认识的原始行，保存时原样写回，避免用户自加的字段被吃掉
	Extra []string

	HelpSrc     string
	ExamplesSrc string
	NotesSrc    string

	HasHelp     bool
	HasExamples bool
	HasNotes    bool
}

// Store 是全部数据的索引。
type Store struct {
	Root string
	// Cats 只含「有内容」的分类，用于浏览与展示
	Cats []*Category
	// AllCats 含全部已登记的分类（包括还没放东西的空分类），
	// 新建条目时要靠它才能选到刚建好的分类。
	AllCats []*Category
	Tools   []*Tool
	byKey   map[string]*Tool
}

type categoriesFile struct {
	Categories []struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Desc  string `json:"desc"`
		Order int    `json:"order"`
	} `json:"categories"`
}

// Load 从 root 目录加载全部数据。
func Load(root string) (*Store, error) {
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("数据目录不可用: %s", root)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("数据目录不是目录: %s", root)
	}
	s := &Store{Root: root, byKey: map[string]*Tool{}}

	// 1. 分类配置
	catMeta := map[string]*Category{}
	if b, err := os.ReadFile(filepath.Join(root, "categories.json")); err == nil {
		var cf categoriesFile
		if err := json.Unmarshal(b, &cf); err == nil {
			for _, c := range cf.Categories {
				catMeta[c.ID] = &Category{ID: c.ID, Name: c.Name, Desc: c.Desc, Order: c.Order}
			}
		}
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		full := filepath.Join(root, name)
		if e.IsDir() {
			cat := catMeta[name]
			if cat == nil {
				cat = &Category{ID: name, Name: dirDisplayName(full, name), Order: 800}
			}
			s.Cats = append(s.Cats, cat)
			s.loadDir(cat, full)
			continue
		}
		if strings.HasSuffix(strings.ToLower(name), ".md") {
			continue // 根目录散落的 md 归入未分类，见下
		}
	}

	// 根目录下的散装 md
	var loose []*Tool
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		if strings.HasPrefix(e.Name(), ".") || strings.HasPrefix(e.Name(), "_") {
			continue
		}
		if t, err := LoadTool(filepath.Join(root, e.Name()), ""); err == nil {
			loose = append(loose, t)
		}
	}
	if len(loose) > 0 {
		cat := catMeta["_root"]
		if cat == nil {
			cat = &Category{ID: "_root", Name: "未分类", Order: 900}
		}
		cat.Tools = append(cat.Tools, loose...)
		s.Cats = append(s.Cats, cat)
	}

	// categories.json 里登记过、但还没建目录的分类也要进索引，
	// 否则「刚登记的空白分类」在界面上会凭空消失
	for id, cat := range catMeta {
		found := false
		for _, have := range s.Cats {
			if have.ID == id {
				found = true
				break
			}
		}
		if !found && len(cat.Tools) == 0 {
			s.Cats = append(s.Cats, cat)
		}
	}

	// 排序 + 建索引
	sort.SliceStable(s.Cats, func(i, j int) bool {
		if s.Cats[i].Order != s.Cats[j].Order {
			return s.Cats[i].Order < s.Cats[j].Order
		}
		return s.Cats[i].ID < s.Cats[j].ID
	})
	s.AllCats = s.Cats
	live := make([]*Category, 0, len(s.Cats))
	for _, c := range s.Cats {
		if len(c.Tools) == 0 {
			continue
		}
		sort.SliceStable(c.Tools, func(i, j int) bool {
			if c.Tools[i].Order != c.Tools[j].Order {
				return c.Tools[i].Order < c.Tools[j].Order
			}
			return c.Tools[i].Name < c.Tools[j].Name
		})
		for _, t := range c.Tools {
			t.Category = c.ID
			s.Tools = append(s.Tools, t)
			s.byKey[strings.ToLower(t.Name)] = t
			for _, a := range t.Aliases {
				k := strings.ToLower(a)
				if _, ok := s.byKey[k]; !ok {
					s.byKey[k] = t
				}
			}
		}
		live = append(live, c)
	}
	s.Cats = live
	return s, nil
}

func dirDisplayName(dir, fallback string) string {
	b, err := os.ReadFile(filepath.Join(dir, "category.json"))
	if err != nil {
		return fallback
	}
	var m struct {
		Name  string `json:"name"`
		Desc  string `json:"desc"`
		Order int    `json:"order"`
	}
	if json.Unmarshal(b, &m) != nil || m.Name == "" {
		return fallback
	}
	return m.Name
}

func (s *Store) loadDir(cat *Category, dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	if b, err := os.ReadFile(filepath.Join(dir, "category.json")); err == nil {
		var m struct {
			Name  string `json:"name"`
			Desc  string `json:"desc"`
			Order int    `json:"order"`
		}
		if json.Unmarshal(b, &m) == nil {
			if m.Name != "" && cat.Order == 800 {
				cat.Name = m.Name
			}
			if m.Desc != "" {
				cat.Desc = m.Desc
			}
			if m.Order != 0 && cat.Order == 800 {
				cat.Order = m.Order
			}
		}
	}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
			continue
		}
		if t, err := LoadTool(filepath.Join(dir, e.Name()), cat.ID); err == nil && t.Name != "" {
			cat.Tools = append(cat.Tools, t)
		}
	}
}

// Find 按名称或别名查找工具（大小写不敏感）。
func (s *Store) Find(name string) *Tool {
	return s.byKey[strings.ToLower(strings.TrimSpace(name))]
}

// ToolHit 是搜索结果。
type ToolHit struct {
	Tool    *Tool
	Field   string
	Snippet string
}

// Search 在名称、别名、标签、描述与正文中搜索。
func (s *Store) Search(kw string) []ToolHit {
	kw = strings.ToLower(strings.TrimSpace(kw))
	if kw == "" {
		return nil
	}
	var hits []ToolHit
	for _, t := range s.Tools {
		if strings.Contains(strings.ToLower(t.Name), kw) {
			hits = append(hits, ToolHit{Tool: t, Field: "名称", Snippet: t.Summary})
			continue
		}
		if containsAny(t.Aliases, kw) || containsAny(t.Tags, kw) {
			hits = append(hits, ToolHit{Tool: t, Field: "标签", Snippet: t.Summary})
			continue
		}
		if strings.Contains(strings.ToLower(t.Summary), kw) {
			hits = append(hits, ToolHit{Tool: t, Field: "描述", Snippet: t.Summary})
			continue
		}
		if sn := t.searchBody(kw); sn != "" {
			hits = append(hits, ToolHit{Tool: t, Field: "内容", Snippet: sn})
		}
	}
	return hits
}

func (t *Tool) searchBody(kw string) string {
	body := t.HelpSrc + "\n" + t.ExamplesSrc + "\n" + t.NotesSrc
	for _, line := range strings.Split(body, "\n") {
		if strings.Contains(strings.ToLower(line), kw) {
			return plainSnippet(line)
		}
	}
	return ""
}

// plainSnippet 去掉行内 markdown 标记，让搜索结果的片段更易读。
func plainSnippet(s string) string {
	for _, m := range []string{"**", "__", "~~", "`", "###", "##", "#", "- ", "> "} {
		s = strings.ReplaceAll(s, m, "")
	}
	return strings.TrimSpace(s)
}

func containsAny(list []string, kw string) bool {
	for _, v := range list {
		if strings.Contains(strings.ToLower(v), kw) {
			return true
		}
	}
	return false
}

// Count 返回收录的工具数。
func (s *Store) Count() int { return len(s.Tools) }
