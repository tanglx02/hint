package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadSeedData(t *testing.T) {
	s, err := Load("../../data")
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	if len(s.Cats) == 0 {
		t.Fatal("没有分类")
	}
	if s.Count() < 5 {
		t.Fatalf("样例数据应当至少 5 个工具，实际 %d", s.Count())
	}
	for _, name := range []string{"nmap", "nuclei", "ffuf", "certipy", "secretsdump"} {
		tl := s.Find(name)
		if tl == nil {
			t.Fatalf("没找到 %s", name)
		}
		if tl.Summary == "" {
			t.Errorf("%s 缺少 summary", name)
		}
		if !tl.HasHelp || !tl.HasExamples || !tl.HasNotes {
			t.Errorf("%s 三段内容不齐: help=%v ex=%v notes=%v", name, tl.HasHelp, tl.HasExamples, tl.HasNotes)
		}
	}
	// 分类按 order 排序
	if s.Cats[0].ID != "recon" {
		t.Errorf("第一个分类应当是 recon，实际 %s", s.Cats[0].ID)
	}
}

func TestAliasesResolve(t *testing.T) {
	s, err := Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	for _, alias := range []string{"nm", "secretsdump.py", "sd"} {
		if s.Find(alias) == nil {
			t.Errorf("别名 %q 解析失败", alias)
		}
	}
	if s.Find("NMAP") == nil {
		t.Error("名称查找应当大小写不敏感")
	}
	if s.Find("not-exist") != nil {
		t.Error("不存在的名字不该返回结果")
	}
}

// 只加文件不改代码就能被识别
func TestNewFileIsPickedUp(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "categories.json"), `{"categories":[{"id":"recon","name":"信息收集","order":10}]}`); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(dir, "recon", "newtool.md"), "---\nname: newtool\nsummary: 新加的工具\n---\n\n## 帮助\n\n-x\n  说明\n"); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Find("newtool") == nil {
		t.Fatal("新加的文件没被识别")
	}
	if s.Cats[0].Name != "信息收集" {
		t.Fatalf("分类名应当来自配置，实际 %q", s.Cats[0].Name)
	}
}

// 目录没登记在 categories.json 里也要能用（显示名退回目录名）
func TestUnknownDirBecomesCategory(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "mydir", "t.md"), "---\nname: t\n---\n\n## 笔记\n\nx\n"); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Cats) != 1 || s.Cats[0].Name != "mydir" {
		t.Fatalf("未登记目录应当自动成为分类: %+v", s.Cats)
	}
}

func writeFile(p, body string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(body), 0o644)
}

// 新建分类要能无损追加，不能把用户写在文件里的 note 字段搞丢
func TestAddCategoryPreservesOtherKeys(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "categories.json"), `{
  "note": "我自己写的说明",
  "categories": [{"id": "recon", "name": "信息收集", "order": 10}]
}`); err != nil {
		t.Fatal(err)
	}
	created, err := AddCategory(dir, "cloud", "云原生", "K8s")
	if err != nil || !created {
		t.Fatalf("应当新增成功: created=%v err=%v", created, err)
	}
	// 重复添加不该产生第二条
	created, err = AddCategory(dir, "cloud", "云原生", "")
	if err != nil || created {
		t.Fatalf("重复添加应当返回 created=false: %v %v", created, err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "categories.json"))
	body := string(b)
	if !strings.Contains(body, "我自己写的说明") {
		t.Errorf("原有说明字段被覆盖了:\n%s", body)
	}
	if strings.Count(body, `"cloud"`) != 1 {
		t.Errorf("cloud 重复写入:\n%s", body)
	}
	if !strings.Contains(body, "云原生") {
		t.Errorf("中文名没写进去:\n%s", body)
	}
	if got := MaxCategoryOrder(dir); got != 20 {
		t.Errorf("order 应当递增到 20，实际 %d", got)
	}
}

// 空分类也要能被 new 选到
func TestEmptyCategoryInAllCats(t *testing.T) {
	dir := t.TempDir()
	if err := writeFile(filepath.Join(dir, "categories.json"), `{"categories":[{"id":"cloud","name":"云原生","order":10}]}`); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "cloud"), 0o755); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Cats) != 0 {
		t.Fatal("空分类不该出现在浏览列表里")
	}
	if len(s.AllCats) != 1 || s.AllCats[0].ID != "cloud" {
		t.Fatal("空分类必须留在 AllCats 里，否则新建条目时选不到")
	}
}
