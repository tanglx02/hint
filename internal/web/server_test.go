package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hint/internal/store"
)

// newTestServer 造一个带样例数据的临时数据目录。
func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	must := func(rel, body string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must("categories.json", `{"categories":[{"id":"recon","name":"信息收集","order":10},{"id":"webtest","name":"Web 攻击","order":20}]}`)
	must("recon/nmap.md", `---
name: nmap
summary: 端口扫描
tags: [扫描, 端口]
order: 10
custom-key: 保留我
---

## 帮助

-p <端口>
  只扫指定端口。

## 示例

### 扫端口

`+"```"+`bash
nmap -p 80 10.0.0.1
`+"```"+`

## 笔记

- 小事
`)
	return New(dir), dir
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any, hdr map[string]string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	var r *http.Request
	if body != nil {
		b, _ := json.Marshal(body)
		r = httptest.NewRequest(method, path, strings.NewReader(string(b)))
		r.Header.Set("Content-Type", "application/json")
	} else {
		r = httptest.NewRequest(method, path, nil)
	}
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func TestIndexServed(t *testing.T) {
	s, _ := newTestServer(t)
	w, _ := doJSON(t, s.Handler(), "GET", "/", nil, nil)
	if w.Code != 200 {
		t.Fatalf("首页状态码 %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "<title>hint") {
		t.Fatal("首页不是编辑器页面")
	}
}

func TestStateListsCategories(t *testing.T) {
	s, _ := newTestServer(t)
	w, _ := doJSON(t, s.Handler(), "GET", "/api/state", nil, nil)
	if w.Code != 200 {
		t.Fatalf("状态码 %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"nmap"`) {
		t.Fatalf("列表里没有 nmap: %s", w.Body.String())
	}
	// 空分类也要出现，否则新建时选不到
	if !strings.Contains(w.Body.String(), `"webtest"`) {
		t.Fatalf("空分类没列出来: %s", w.Body.String())
	}
}

func TestLoadTool(t *testing.T) {
	s, _ := newTestServer(t)
	w, out := doJSON(t, s.Handler(), "GET", "/api/tool?path=recon/nmap.md", nil, nil)
	if w.Code != 200 {
		t.Fatalf("状态码 %d body=%s", w.Code, w.Body.String())
	}
	if out["name"] != "nmap" {
		t.Fatalf("name=%v", out["name"])
	}
	if !strings.Contains(fmt.Sprint(out["help"]), "-p <端口>") {
		t.Fatalf("help 没读到: %v", out["help"])
	}
	if !strings.Contains(fmt.Sprint(out["notes"]), "小事") {
		t.Fatalf("notes 没读到: %v", out["notes"])
	}
}

func TestSaveRoundTrip(t *testing.T) {
	s, dir := newTestServer(t)
	body := map[string]any{
		"path": "recon/nmap.md", "name": "nmap", "category": "recon",
		"summary": "新描述", "aliases": "nm，nmap", "tags": "扫描、端口", "order": 5,
		"help":     "### 端口\n\n-p <端口>\n  只扫指定端口。\n",
		"examples": "### 例子\n\n```bash\nnmap -p 80 x\n```\n",
		"notes":    "改过的笔记\n",
	}
	w, out := doJSON(t, s.Handler(), "POST", "/api/save", body, nil)
	if w.Code != 200 || out["ok"] != true {
		t.Fatalf("保存失败 %d %s", w.Code, w.Body.String())
	}
	// 落盘后能被正常加载，三段齐全
	tl, err := store.LoadTool(filepath.Join(dir, "recon", "nmap.md"), "recon")
	if err != nil {
		t.Fatal(err)
	}
	if !tl.HasHelp || !tl.HasExamples || !tl.HasNotes {
		t.Fatal("三段没齐")
	}
	if tl.Summary != "新描述" || tl.Order != 5 {
		t.Fatalf("元信息没写对: %+v", tl)
	}
	// 别名里跟工具名重复的会被去重，所以只剩 nm
	if len(tl.Aliases) != 1 || tl.Aliases[0] != "nm" {
		t.Fatalf("别名解析不对: %v", tl.Aliases)
	}
	if len(tl.Tags) != 2 {
		t.Fatalf("标签解析不对: %v", tl.Tags)
	}
	// 未知字段要保留
	if len(tl.Extra) == 0 || !strings.Contains(strings.Join(tl.Extra, "\n"), "custom-key") {
		t.Fatalf("自定义字段被吃掉了: %v", tl.Extra)
	}
}

func TestSaveCreatesNewTool(t *testing.T) {
	s, dir := newTestServer(t)
	w, out := doJSON(t, s.Handler(), "POST", "/api/save", map[string]any{
		"path": "", "name": "ffuf", "category": "webtest", "summary": "fuzz",
		"help": "h\n  说明\n", "examples": "", "notes": "",
	}, nil)
	if w.Code != 200 {
		t.Fatalf("新建失败 %d %s", w.Code, w.Body.String())
	}
	if out["path"] != "webtest/ffuf.md" {
		t.Fatalf("路径不对: %v", out["path"])
	}
	if _, err := os.Stat(filepath.Join(dir, "webtest", "ffuf.md")); err != nil {
		t.Fatal("文件没写出来")
	}
	// 重名要拒绝，不能悄悄覆盖
	w2, _ := doJSON(t, s.Handler(), "POST", "/api/save", map[string]any{
		"path": "", "name": "ffuf", "category": "webtest", "help": "x",
	}, nil)
	if w2.Code != 409 {
		t.Fatalf("同名应当 409，实际 %d", w2.Code)
	}
}

func TestSaveBlocksCredential(t *testing.T) {
	s, dir := newTestServer(t)
	body := map[string]any{
		"path": "recon/nmap.md", "name": "nmap", "category": "recon",
		"notes": "连接方式 password=Hunter2Secret\n",
	}
	w, out := doJSON(t, s.Handler(), "POST", "/api/save", body, nil)
	if w.Code != 409 {
		t.Fatalf("应当拦下，实际 %d", w.Code)
	}
	if _, ok := out["warnings"]; !ok {
		t.Fatalf("没返回 warnings: %v", out)
	}
	// 原文件不该被改动
	b, _ := os.ReadFile(filepath.Join(dir, "recon", "nmap.md"))
	if strings.Contains(string(b), "Hunter2Secret") {
		t.Fatal("被拦下的内容还是写进去了")
	}
	// force 才写
	body["force"] = true
	w2, _ := doJSON(t, s.Handler(), "POST", "/api/save", body, nil)
	if w2.Code != 200 {
		t.Fatalf("force 后应当成功，实际 %d", w2.Code)
	}
}

func TestPathTraversalRejected(t *testing.T) {
	s, _ := newTestServer(t)
	bad := []string{
		"../evil.md",
		"recon/../../evil.md",
		"a/../../../../Windows/win.ini.md",
		"recon/nmap.txt",
		"/etc/passwd.md",
		"",
	}
	for _, p := range bad {
		w, _ := doJSON(t, s.Handler(), "GET", "/api/tool?path="+p, nil, nil)
		if w.Code == 200 {
			t.Fatalf("非法路径 %q 被放行了", p)
		}
		wd, _ := doJSON(t, s.Handler(), "POST", "/api/delete", map[string]any{"path": p}, nil)
		if wd.Code == 200 {
			t.Fatalf("非法路径 %q 被允许删除", p)
		}
	}
}

func TestCrossOriginBlocked(t *testing.T) {
	s, _ := newTestServer(t)
	body := map[string]any{"path": "recon/nmap.md", "name": "nmap", "category": "recon"}
	w, _ := doJSON(t, s.Handler(), "POST", "/api/save", body, map[string]string{"Origin": "https://evil.example"})
	if w.Code != 403 {
		t.Fatalf("跨站请求应当 403，实际 %d", w.Code)
	}
	// 本机来源放行
	w2, _ := doJSON(t, s.Handler(), "POST", "/api/save", body, map[string]string{"Origin": "http://127.0.0.1:7788"})
	if w2.Code != 200 {
		t.Fatalf("本机来源应当放行，实际 %d", w2.Code)
	}
	// 非 JSON 请求体拒绝（挡住表单式 CSRF）
	r := httptest.NewRequest("POST", "/api/save", strings.NewReader("path=x"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, r)
	if rec.Code != 415 {
		t.Fatalf("非 JSON 应当 415，实际 %d", rec.Code)
	}
}

func TestPreviewRenders(t *testing.T) {
	s, _ := newTestServer(t)
	w, out := doJSON(t, s.Handler(), "POST", "/api/preview", map[string]any{
		"name":     "nmap",
		"help":     "### 目标\n\n-p <端口>\n  只扫指定端口。\n",
		"examples": "",
		"notes":    "## 标题\n\n正文\n",
		"width":    80,
	}, nil)
	if w.Code != 200 {
		t.Fatalf("预览失败 %d", w.Code)
	}
	help, _ := out["帮助"].([]any)
	if len(help) == 0 {
		t.Fatalf("帮助预览为空: %v", out)
	}
	joined := fmt.Sprint(help)
	if !strings.Contains(joined, "只扫指定端口") {
		t.Fatalf("预览内容不对: %s", joined)
	}
}

func TestCreateCategory(t *testing.T) {
	s, dir := newTestServer(t)
	w, out := doJSON(t, s.Handler(), "POST", "/api/category", map[string]any{
		"name": "云原生", "id": "cloud", "desc": "K8s",
	}, nil)
	if w.Code != 200 {
		t.Fatalf("建分类失败 %d %s", w.Code, w.Body.String())
	}
	if out["id"] != "cloud" {
		t.Fatalf("id 不对: %v", out["id"])
	}
	if st, err := os.Stat(filepath.Join(dir, "cloud")); err != nil || !st.IsDir() {
		t.Fatal("目录没建出来")
	}
	// 同名再来一次要拒绝
	w2, _ := doJSON(t, s.Handler(), "POST", "/api/category", map[string]any{"name": "云原生"}, nil)
	if w2.Code != 409 {
		t.Fatalf("重名应当 409，实际 %d", w2.Code)
	}
}

func TestCategoryUpdateRenameAndDesc(t *testing.T) {
	s, dir := newTestServer(t)
	h := s.Handler()
	w, out := doJSON(t, h, "POST", "/api/category/update", map[string]any{
		"id": "webtest", "name": "Web 安全", "desc": "改过的说明", "order": 5,
	}, nil)
	if w.Code != 200 || out["name"] != "Web 安全" {
		t.Fatalf("改分类失败 %d %s", w.Code, w.Body.String())
	}
	// state 里名字、说明、顺序都要更新
	w2, _ := doJSON(t, h, "GET", "/api/state", nil, nil)
	if w2.Code != 200 {
		t.Fatal(w2.Body.String())
	}
	var got struct {
		Categories []struct {
			ID, Name, Desc string
			Order          int
		} `json:"categories"`
	}
	if err := json.Unmarshal(w2.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Categories) != 2 || got.Categories[0].ID != "webtest" || got.Categories[0].Order != 5 {
		t.Fatalf("顺序没更新: %s", w2.Body.String())
	}
	if got.Categories[0].Name != "Web 安全" || got.Categories[0].Desc != "改过的说明" {
		t.Fatalf("名字/说明没更新: %s", w2.Body.String())
	}
	// 配置文件里也在
	b, _ := os.ReadFile(filepath.Join(dir, "categories.json"))
	if !strings.Contains(string(b), "Web 安全") {
		t.Fatalf("没写回配置: %s", b)
	}
	// 重名要拒绝
	w3, _ := doJSON(t, h, "POST", "/api/category/update", map[string]any{
		"id": "webtest", "name": "信息收集",
	}, nil)
	if w3.Code != 409 {
		t.Fatalf("重名应 409，实际 %d", w3.Code)
	}
}

func TestCategoryReorder(t *testing.T) {
	s, _ := newTestServer(t)
	h := s.Handler()
	w, _ := doJSON(t, h, "POST", "/api/category/reorder", map[string]any{
		"ids": []string{"webtest", "recon"},
	}, nil)
	if w.Code != 200 {
		t.Fatalf("排序失败 %d %s", w.Code, w.Body.String())
	}
	w2, body := doJSON(t, h, "GET", "/api/state", nil, nil)
	s1, _ := body["categories"].([]any)
	if w2.Code != 200 || len(s1) != 2 || fmt.Sprint(s1[0].(map[string]any)["id"]) != "webtest" {
		t.Fatalf("state 顺序不对: %s", w2.Body.String())
	}
	// 非法 ID 拒绝
	w3, _ := doJSON(t, h, "POST", "/api/category/reorder", map[string]any{
		"ids": []string{"../evil"},
	}, nil)
	if w3.Code != 400 {
		t.Fatalf("非法 ID 应 400，实际 %d", w3.Code)
	}
}

func TestCategoryDeleteNeedsForce(t *testing.T) {
	s, dir := newTestServer(t)
	h := s.Handler()
	// 有条目的分类：先拦一下，确认后 force 删除
	w, out := doJSON(t, h, "POST", "/api/category/delete", map[string]any{"id": "recon"}, nil)
	if w.Code != 409 || out["count"] != float64(1) {
		t.Fatalf("应提示有条目 %d %v", w.Code, out)
	}
	w2, _ := doJSON(t, h, "POST", "/api/category/delete", map[string]any{"id": "recon", "force": true}, nil)
	if w2.Code != 200 {
		t.Fatalf("force 删除失败 %d %s", w2.Code, w2.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "recon", "nmap.md")); !os.IsNotExist(err) {
		t.Fatal("条目没删掉")
	}
	st, err := store.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range st.AllCats {
		if c.ID == "recon" {
			t.Fatal("分类登记还在")
		}
	}
	// 空分类直接删
	w3, _ := doJSON(t, h, "POST", "/api/category/delete", map[string]any{"id": "webtest"}, nil)
	if w3.Code != 200 {
		t.Fatalf("空分类删除失败 %d %s", w3.Code, w3.Body.String())
	}
	// 非法 ID 拒绝
	w4, _ := doJSON(t, h, "POST", "/api/category/delete", map[string]any{"id": "../evil", "force": true}, nil)
	if w4.Code != 400 {
		t.Fatalf("非法 ID 应 400，实际 %d", w4.Code)
	}
}

func TestDeleteTool(t *testing.T) {
	s, dir := newTestServer(t)
	w, _ := doJSON(t, s.Handler(), "POST", "/api/delete", map[string]any{"path": "recon/nmap.md"}, nil)
	if w.Code != 200 {
		t.Fatalf("删除失败 %d", w.Code)
	}
	if _, err := os.Stat(filepath.Join(dir, "recon", "nmap.md")); !os.IsNotExist(err) {
		t.Fatal("文件还在")
	}
}

func TestSearchBodyAndName(t *testing.T) {
	s, _ := newTestServer(t)
	h := s.Handler()
	w, out := doJSON(t, h, "GET", "/api/search?q="+url.QueryEscape("指定端口"), nil, nil)
	if w.Code != 200 {
		t.Fatalf("搜索失败 %d", w.Code)
	}
	hits, _ := out["hits"].([]any)
	if len(hits) == 0 {
		t.Fatalf("正文搜索无结果: %s", w.Body.String())
	}
	first, _ := hits[0].(map[string]any)
	if first["path"] != "recon/nmap.md" || first["where"] != "帮助" {
		t.Fatalf("结果不对: %v", first)
	}
	// 名称也能搜到
	w2, out2 := doJSON(t, h, "GET", "/api/search?q=nmap", nil, nil)
	if w2.Code != 200 || fmt.Sprint(out2["hits"]) == "[]" {
		t.Fatalf("名称搜索失败: %s", w2.Body.String())
	}
}

func TestToolReturnsRawMarkdown(t *testing.T) {
	s, _ := newTestServer(t)
	_, out := doJSON(t, s.Handler(), "GET", "/api/tool?path=recon/nmap.md", nil, nil)
	raw := fmt.Sprint(out["raw"])
	if !strings.Contains(raw, "## 帮助") || !strings.Contains(raw, "custom-key: 保留我") {
		t.Fatalf("原文没带出来: %q", raw)
	}
}

func TestRawWriteAndCredentialGuard(t *testing.T) {
	s, dir := newTestServer(t)
	h := s.Handler()
	doc := "---\nname: nmap\n---\n\n## 帮助\n\n-p <端口>\n  改过的原文。\n"
	w, _ := doJSON(t, h, "POST", "/api/rawwrite", map[string]any{
		"path": "recon/nmap.md", "content": doc,
	}, nil)
	if w.Code != 200 {
		t.Fatalf("原文写入失败 %d %s", w.Code, w.Body.String())
	}
	b, _ := os.ReadFile(filepath.Join(dir, "recon", "nmap.md"))
	if !strings.Contains(string(b), "改过的原文") {
		t.Fatal("原文没写进去")
	}
	// 凭据拦截；force 才写
	w2, _ := doJSON(t, h, "POST", "/api/rawwrite", map[string]any{
		"path": "recon/nmap.md", "content": "password=Hunter2Secret",
	}, nil)
	if w2.Code != 409 {
		t.Fatalf("原文也应拦凭据，实际 %d", w2.Code)
	}
	w3, _ := doJSON(t, h, "POST", "/api/rawwrite", map[string]any{
		"path": "recon/nmap.md", "content": "password=Hunter2Secret", "force": true,
	}, nil)
	if w3.Code != 200 {
		t.Fatalf("force 后应成功，实际 %d", w3.Code)
	}
}

func TestMoveAndDuplicate(t *testing.T) {
	s, dir := newTestServer(t)
	h := s.Handler()
	w, out := doJSON(t, h, "POST", "/api/move", map[string]any{
		"path": "recon/nmap.md", "name": "portscan", "category": "webtest",
	}, nil)
	if w.Code != 200 || out["path"] != "webtest/portscan.md" {
		t.Fatalf("移动失败 %d %s", w.Code, w.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "recon", "nmap.md")); !os.IsNotExist(err) {
		t.Fatal("移动后原文件还在")
	}
	w2, out2 := doJSON(t, h, "POST", "/api/duplicate", map[string]any{
		"path": "webtest/portscan.md", "name": "portscan-copy", "category": "recon",
	}, nil)
	if w2.Code != 200 || out2["path"] != "recon/portscan-copy.md" {
		t.Fatalf("复制失败 %d %s", w2.Code, w2.Body.String())
	}
	if _, err := os.Stat(filepath.Join(dir, "webtest", "portscan.md")); err != nil {
		t.Fatal("复制不应删掉原文件")
	}
	// 未知 frontmatter 字段跟着走
	b, _ := os.ReadFile(filepath.Join(dir, "recon", "portscan-copy.md"))
	if !strings.Contains(string(b), "custom-key: 保留我") {
		t.Fatal("移动/复制时丢了自定义字段")
	}
	// 重名要拒绝
	w3, _ := doJSON(t, h, "POST", "/api/duplicate", map[string]any{
		"path": "webtest/portscan.md", "name": "portscan", "category": "webtest",
	}, nil)
	if w3.Code != 409 {
		t.Fatalf("同目录重名应 409，实际 %d", w3.Code)
	}
}

func TestPreviewIncludesAllSection(t *testing.T) {
	s, _ := newTestServer(t)
	_, out := doJSON(t, s.Handler(), "POST", "/api/preview", map[string]any{
		"name": "nmap", "help": "-p <端口>\n  指定端口。\n",
		"examples": "```bash\nnmap -p 80 x\n```\n", "notes": "踩坑记录\n", "width": 80,
	}, nil)
	all, _ := out["全部"].([]any)
	if len(all) == 0 || !strings.Contains(fmt.Sprint(all), "指定端口") {
		t.Fatalf("全部预览不对: %v", out["全部"])
	}
}
