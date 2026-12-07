// Package web 提供一个本地网页界面，用来更快地录入/编辑条目。
//
// 设计约束：
//   - 只监听 127.0.0.1，不对外网开放
//   - 只用标准库（net/http + embed），不引入任何依赖
//   - 不执行任何命令，只读写数据目录里的 .md
//   - POST 一律要求 application/json，并校验 Origin，防止别的网页跨站写入
package web

import (
	"embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"hint/internal/audit"
	"hint/internal/render"
	"hint/internal/scaffold"
	"hint/internal/store"
	"hint/internal/theme"
)

//go:embed ui/index.html
var uiFS embed.FS

// Server 是本地编辑器服务。
type Server struct {
	Root string
	ln   net.Listener
	addr string
}

// New 创建一个指向数据目录的服务。
func New(root string) *Server {
	return &Server{Root: root}
}

// Listen 绑定回环地址；端口被占用时自动往后找。
func (s *Server) Listen(port int) error {
	ln, port2, err := listenLoop(port)
	if err != nil {
		return err
	}
	s.ln = ln
	s.addr = fmt.Sprintf("127.0.0.1:%d", port2)
	return nil
}

func listenLoop(port int) (net.Listener, int, error) {
	var lastErr error
	for i := 0; i < 20; i++ {
		p := port + i
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			return ln, p, nil
		}
		lastErr = err
	}
	return nil, 0, lastErr
}

// URL 返回访问地址。
func (s *Server) URL() string { return "http://" + s.addr }

// Serve 阻塞提供服务。
func (s *Server) Serve() error {
	return http.Serve(s.ln, s.Handler())
}

// Handler 返回路由（测试也用它）。
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/tool", s.handleTool)
	mux.HandleFunc("/api/save", s.handleSave)
	mux.HandleFunc("/api/delete", s.handleDelete)
	mux.HandleFunc("/api/category", s.handleCategory)
	mux.HandleFunc("/api/category/update", s.handleCategoryUpdate)
	mux.HandleFunc("/api/category/delete", s.handleCategoryDelete)
	mux.HandleFunc("/api/category/reorder", s.handleCategoryReorder)
	mux.HandleFunc("/api/preview", s.handlePreview)
	mux.HandleFunc("/api/search", s.handleSearch)
	mux.HandleFunc("/api/rawwrite", s.handleRawWrite)
	mux.HandleFunc("/api/move", s.handleMove)
	mux.HandleFunc("/api/duplicate", s.handleDuplicate)
	return s.guard(mux)
}

// ---------- 中间件 ----------

func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				writeErr(w, 415, "需要 Content-Type: application/json")
				return
			}
			// 浏览器跨站发起的请求一定带 Origin；只允许本机来源
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || !isLoopback(u.Hostname()) {
					writeErr(w, 403, "不允许跨站请求")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopback(host string) bool {
	if host == "localhost" || host == "" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// ---------- 页面 ----------

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	b, err := uiFS.ReadFile("ui/index.html")
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write(b)
}

// ---------- 数据结构 ----------

type toolItem struct {
	Path    string   `json:"path"`
	Name    string   `json:"name"`
	Summary string   `json:"summary"`
	Tags    []string `json:"tags"`
}

type catItem struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Desc  string     `json:"desc"`
	Order int        `json:"order"`
	Tools []toolItem `json:"tools"`
}

type stateResp struct {
	Root       string    `json:"root"`
	Categories []catItem `json:"categories"`
	Total      int       `json:"total"`
}

type toolResp struct {
	Path     string   `json:"path"`
	Name     string   `json:"name"`
	Summary  string   `json:"summary"`
	Category string   `json:"category"`
	Order    int      `json:"order"`
	Aliases  []string `json:"aliases"`
	Tags     []string `json:"tags"`
	Help     string   `json:"help"`
	Examples string   `json:"examples"`
	Notes    string   `json:"notes"`
	Raw      string   `json:"raw"`
}

// ---------- /api/state ----------

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	st, err := store.Load(s.Root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	resp := stateResp{Root: s.Root}
	for _, c := range st.Cats {
		item := catItem{ID: c.ID, Name: c.Name, Desc: c.Desc, Order: c.Order, Tools: []toolItem{}}
		for _, t := range c.Tools {
			rel, _ := filepath.Rel(s.Root, t.Path)
			item.Tools = append(item.Tools, toolItem{
				Path:    filepath.ToSlash(rel),
				Name:    t.Name,
				Summary: t.Summary,
				Tags:    t.Tags,
			})
		}
		resp.Categories = append(resp.Categories, item)
	}
	// 空分类也列出来，方便往里加东西
	for _, c := range st.AllCats {
		found := false
		for _, have := range resp.Categories {
			if have.ID == c.ID {
				found = true
				break
			}
		}
		if !found {
			resp.Categories = append(resp.Categories, catItem{ID: c.ID, Name: c.Name, Desc: c.Desc, Order: c.Order, Tools: []toolItem{}})
		}
	}
	// 按 categories.json 里的 order 排，跟终端里的顺序保持一致
	sort.SliceStable(resp.Categories, func(i, j int) bool {
		if resp.Categories[i].Order != resp.Categories[j].Order {
			return resp.Categories[i].Order < resp.Categories[j].Order
		}
		return resp.Categories[i].ID < resp.Categories[j].ID
	})
	resp.Total = st.Count()
	writeJSON(w, 200, resp)
}

// ---------- /api/tool ----------

func (s *Server) handleTool(w http.ResponseWriter, r *http.Request) {
	abs, rel, err := s.safePath(r.URL.Query().Get("path"))
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	t, err := store.LoadTool(abs, "")
	if err != nil {
		writeErr(w, 404, "读不到这个文件")
		return
	}
	rawBytes, _ := os.ReadFile(abs) // 原文只读展示，读不到就留空
	writeJSON(w, 200, toolResp{
		Path:     rel,
		Raw:      string(rawBytes),
		Name:     t.Name,
		Summary:  t.Summary,
		Category: filepath.Base(filepath.Dir(abs)),
		Order:    t.Order,
		Aliases:  t.Aliases,
		Tags:     t.Tags,
		Help:     t.HelpSrc,
		Examples: t.ExamplesSrc,
		Notes:    t.NotesSrc,
	})
}

// ---------- /api/save ----------

type saveReq struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Summary  string `json:"summary"`
	Aliases  string `json:"aliases"`
	Tags     string `json:"tags"`
	Order    int    `json:"order"`
	Help     string `json:"help"`
	Examples string `json:"examples"`
	Notes    string `json:"notes"`
	Force    bool   `json:"force"`
}

type saveResp struct {
	OK       bool            `json:"ok"`
	Path     string          `json:"path"`
	Warnings []audit.Finding `json:"warnings,omitempty"`
}

func (s *Server) handleSave(w http.ResponseWriter, r *http.Request) {
	var in saveReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		writeErr(w, 400, "工具名不能为空")
		return
	}
	if in.Category == "" {
		writeErr(w, 400, "必须选一个分类")
		return
	}

	// 目标路径
	var abs, rel string
	var err error
	if strings.TrimSpace(in.Path) != "" {
		abs, rel, err = s.safePath(in.Path)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
	} else {
		// 新建：分类目录 + 由工具名推出来的文件名
		catDir := filepath.Join(s.Root, filepath.FromSlash(safeDir(in.Category)))
		base := scaffold.ID(in.Name, "tool")
		abs = filepath.Join(catDir, base+".md")
		if _, statErr := os.Stat(abs); statErr == nil {
			writeErr(w, 409, fmt.Sprintf("已经存在 %s/%s.md，换一个名字或者直接编辑它", in.Category, base))
			return
		}
		rel, _ = filepath.Rel(s.Root, abs)
		rel = filepath.ToSlash(rel)
	}

	// 保留原有 frontmatter 里程序不认识的字段
	var extra []string
	if t, loadErr := store.LoadTool(abs, ""); loadErr == nil {
		extra = t.Extra
	}

	// 保存前跑凭据自检
	text := in.Help + "\n" + in.Examples + "\n" + in.Notes
	warnings := audit.ScanText(text)
	if len(warnings) > 0 && !in.Force {
		writeJSON(w, 409, saveResp{OK: false, Path: rel, Warnings: warnings})
		return
	}

	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	doc := buildDoc(in, extra)
	if err := os.WriteFile(abs, []byte(doc), 0o644); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, saveResp{OK: true, Path: rel, Warnings: warnings})
}

func buildDoc(in saveReq, extra []string) string {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("name: " + oneLine(in.Name) + "\n")
	b.WriteString("aliases: [" + joinList(in.Aliases) + "]\n")
	b.WriteString("tags: [" + joinList(in.Tags) + "]\n")
	if s := oneLine(in.Summary); s != "" {
		b.WriteString("summary: " + s + "\n")
	}
	order := in.Order
	if order <= 0 {
		order = 100
	}
	b.WriteString("order: " + strconv.Itoa(order) + "\n")
	for _, e := range extra {
		b.WriteString(e + "\n")
	}
	b.WriteString("---\n")
	body := []struct {
		title string
		text  string
	}{
		{"## 帮助", in.Help},
		{"## 示例", in.Examples},
		{"## 笔记", in.Notes},
	}
	for _, sec := range body {
		b.WriteString("\n" + sec.title + "\n\n")
		if t := strings.TrimSpace(sec.text); t != "" {
			b.WriteString(t + "\n")
		}
	}
	return b.String()
}

func oneLine(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

// joinList 把 "a, b，c" 拆干净再拼回去。
func joinList(s string) string {
	s = strings.NewReplacer("，", ",", "、", ",", "\n", ",").Replace(s)
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}

// ---------- /api/delete ----------

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path string `json:"path"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	abs, _, err := s.safePath(in.Path)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	if err := os.Remove(abs); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// ---------- /api/category ----------

func (s *Server) handleCategory(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		ID   string `json:"id"`
		Desc string `json:"desc"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		writeErr(w, 400, "分类名不能为空")
		return
	}
	st, err := store.Load(s.Root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	used := map[string]bool{}
	for _, c := range st.AllCats {
		used[c.ID] = true
		if c.Name == in.Name {
			writeErr(w, 409, "这个分类已经存在了")
			return
		}
	}
	id := scaffold.ID(in.ID, "")
	if id == "" {
		id = scaffold.ID(in.Name, scaffold.NextID("cat", used))
	}
	for used[id] {
		id = scaffold.NextID(id+"-", used)
	}
	if _, err := store.AddCategory(s.Root, id, in.Name, strings.TrimSpace(in.Desc)); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if err := os.MkdirAll(filepath.Join(s.Root, id), 0o755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]string{"id": id, "name": in.Name})
}

// ---------- /api/category/update ----------

func (s *Server) handleCategoryUpdate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Desc  string `json:"desc"`
		Order *int   `json:"order"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	in.ID = strings.TrimSpace(in.ID)
	in.Name = strings.TrimSpace(in.Name)
	if !validCatID(in.ID) {
		writeErr(w, 400, "非法的分类 ID")
		return
	}
	if in.Name == "" {
		writeErr(w, 400, "分类名不能为空")
		return
	}
	st, err := store.Load(s.Root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var cur *store.Category
	for _, c := range st.AllCats {
		if c.ID == in.ID {
			cur = c
		} else if c.Name == in.Name {
			writeErr(w, 409, "这个分类名已经存在了")
			return
		}
	}
	if cur == nil {
		writeErr(w, 404, "分类不存在")
		return
	}
	order := cur.Order
	if in.Order != nil {
		order = *in.Order
	}
	ok, err := store.UpdateCategory(s.Root, in.ID, in.Name, strings.TrimSpace(in.Desc), order)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if !ok {
		writeErr(w, 404, "分类不存在")
		return
	}
	// 老格式目录里的 category.json 也跟着改，免得两处描述打架
	_ = store.UpdateCategoryDirMeta(s.Root, in.ID, in.Name, strings.TrimSpace(in.Desc), order)
	writeJSON(w, 200, map[string]any{"id": in.ID, "name": in.Name, "desc": in.Desc, "order": order})
}

// ---------- /api/category/delete ----------

func (s *Server) handleCategoryDelete(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID    string `json:"id"`
		Force bool   `json:"force"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	id := strings.TrimSpace(in.ID)
	if !validCatID(id) {
		writeErr(w, 400, "非法的分类 ID")
		return
	}
	st, err := store.Load(s.Root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	var cat *store.Category
	for _, c := range st.AllCats {
		if c.ID == id {
			cat = c
			break
		}
	}
	if cat == nil {
		writeErr(w, 404, "分类不存在")
		return
	}
	n := len(cat.Tools)
	if n > 0 && !in.Force {
		writeJSON(w, 409, map[string]any{
			"error": "这个分类下还有 " + strconv.Itoa(n) + " 个条目，确认要连条目一起删掉吗？",
			"count": n,
		})
		return
	}
	if _, err := store.DeleteCategory(s.Root, id); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	// 只清这个分类目录里的 .md 和 category.json，别碰用户放的其他文件
	dir := filepath.Join(s.Root, id)
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() {
				continue
			}
			low := strings.ToLower(name)
			if strings.HasSuffix(low, ".md") || low == "category.json" {
				_ = os.Remove(filepath.Join(dir, name))
			}
		}
		// 目录空了就一并去掉，非空（用户自己的文件）保留
		if rest, err := os.ReadDir(dir); err == nil && len(rest) == 0 {
			_ = os.Remove(dir)
		}
	}
	writeJSON(w, 200, map[string]any{"id": id, "deleted": n})
}

// ---------- /api/category/reorder ----------

func (s *Server) handleCategoryReorder(w http.ResponseWriter, r *http.Request) {
	var in struct {
		IDs []string `json:"ids"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	for _, id := range in.IDs {
		if !validCatID(id) {
			writeErr(w, 400, "非法的分类 ID："+id)
			return
		}
	}
	if err := store.ReorderCategories(s.Root, in.IDs); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if st2, err := store.Load(s.Root); err == nil {
		for _, c := range st2.AllCats {
			_ = store.UpdateCategoryDirOrder(s.Root, c.ID, c.Order)
		}
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// validCatID 拒绝带分隔符、指向别处或虚拟「未分类」的分类 ID。
func validCatID(id string) bool {
	if id == "" || id == "." || id == ".." || id == "_root" {
		return false
	}
	if strings.ContainsAny(id, "/\\") {
		return false
	}
	return id == safeDir(id)
}

// ---------- /api/preview ----------

func (s *Server) handlePreview(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name     string `json:"name"`
		Help     string `json:"help"`
		Examples string `json:"examples"`
		Notes    string `json:"notes"`
		Width    int    `json:"width"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	width := in.Width
	if width < 40 {
		width = 90
	}
	if width > 200 {
		width = 200
	}
	t := &store.Tool{
		Name:        in.Name,
		HelpSrc:     in.Help,
		ExamplesSrc: in.Examples,
		NotesSrc:    in.Notes,
	}
	t.HasHelp = strings.TrimSpace(in.Help) != ""
	t.HasExamples = strings.TrimSpace(in.Examples) != ""
	t.HasNotes = strings.TrimSpace(in.Notes) != ""

	old := theme.NoColor
	theme.NoColor = true
	out := map[string][]string{}
	for _, sec := range []int{render.SecHelp, render.SecExamples, render.SecNotes, render.SecAll} {
		out[render.SectionName(sec)] = render.Build(t, sec, width)
	}
	theme.NoColor = old
	writeJSON(w, 200, out)
}

// ---------- /api/search：跨全部段落全文搜索 ----------

type searchHit struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Where    string `json:"where"`
	Snippet  string `json:"snippet"`
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	hits := []searchHit{}
	if q == "" {
		writeJSON(w, 200, map[string]any{"hits": hits})
		return
	}
	st, err := store.Load(s.Root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	strip := strings.NewReplacer("**", "", "`", "", "### ", "", "## ", "")
	for _, t := range st.Tools {
		rel, _ := filepath.Rel(s.Root, t.Path)
		rel = filepath.ToSlash(rel)
		if strings.Contains(strings.ToLower(t.Name), q) ||
			strings.Contains(strings.ToLower(t.Summary), q) ||
			strings.Contains(strings.ToLower(strings.Join(t.Tags, " ")), q) {
			sn := t.Summary
			if sn == "" {
				sn = strings.Join(t.Tags, " · ")
			}
			hits = append(hits, searchHit{Path: rel, Name: t.Name, Category: t.Category, Where: "名称", Snippet: sn})
			continue
		}
		for _, sec := range []struct{ name, text string }{
			{"帮助", t.HelpSrc}, {"示例", t.ExamplesSrc}, {"笔记", t.NotesSrc},
		} {
			found := false
			for _, line := range strings.Split(sec.text, "\n") {
				if !strings.Contains(strings.ToLower(line), q) {
					continue
				}
				sn := strings.TrimSpace(strip.Replace(line))
				if len([]rune(sn)) > 90 {
					sn = string([]rune(sn)[:90]) + "…"
				}
				hits = append(hits, searchHit{Path: rel, Name: t.Name, Category: t.Category, Where: sec.name, Snippet: sn})
				found = true
				break
			}
			if found {
				break
			}
		}
		if len(hits) >= 80 {
			break
		}
	}
	writeJSON(w, 200, map[string]any{"hits": hits})
}

// ---------- /api/rawwrite：直接写整份 markdown（高级模式） ----------

func (s *Server) handleRawWrite(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Path    string `json:"path"`
		Content string `json:"content"`
		Force   bool   `json:"force"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	abs, rel, err := s.safePath(in.Path)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	warnings := audit.ScanText(in.Content)
	if len(warnings) > 0 && !in.Force {
		writeJSON(w, 409, saveResp{OK: false, Path: rel, Warnings: warnings})
		return
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if err := os.WriteFile(abs, []byte(in.Content), 0o644); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, saveResp{OK: true, Path: rel})
}

// ---------- /api/move、/api/duplicate ----------

type relocateReq struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

// relocate 把条目写到新位置；removeOld 为真时删除原文件。
func (s *Server) relocate(w http.ResponseWriter, r *http.Request, removeOld bool) {
	var in relocateReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, 400, "请求体解析失败")
		return
	}
	abs, _, err := s.safePath(in.Path)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	t, err := store.LoadTool(abs, "")
	if err != nil {
		writeErr(w, 404, "读不到原文件")
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		name = t.Name
	}
	cat := safeDir(in.Category)
	if strings.TrimSpace(in.Category) == "" {
		cat = filepath.Base(filepath.Dir(abs))
	}
	// 分类可能已登记但目录还没建（比如手改了 categories.json），这里补建
	st, err := store.Load(s.Root)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	known := false
	for _, c := range st.AllCats {
		if c.ID == cat {
			known = true
			break
		}
	}
	if !known {
		writeErr(w, 400, "目标分类不存在，请先建分类")
		return
	}
	if err := os.MkdirAll(filepath.Join(s.Root, cat), 0o755); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	newAbs, _ := filepath.Abs(filepath.Join(s.Root, cat, scaffold.ID(name, "tool")+".md"))
	abs, _ = filepath.Abs(abs)
	if abs != newAbs {
		if _, err := os.Stat(newAbs); err == nil {
			writeErr(w, 409, "目标名字已经存在，换一个")
			return
		}
	} else if !removeOld {
		writeErr(w, 409, "同分类下已经叫这个名字了，换一个")
		return
	}
	doc := buildDoc(saveReq{
		Name:     name,
		Category: cat,
		Summary:  t.Summary,
		Aliases:  strings.Join(t.Aliases, ", "),
		Tags:     strings.Join(t.Tags, ", "),
		Order:    t.Order,
		Help:     t.HelpSrc,
		Examples: t.ExamplesSrc,
		Notes:    t.NotesSrc,
	}, t.Extra)
	if err := os.WriteFile(newAbs, []byte(doc), 0o644); err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	if removeOld && newAbs != abs {
		if err := os.Remove(abs); err != nil {
			writeErr(w, 500, err.Error())
			return
		}
	}
	rel, _ := filepath.Rel(s.Root, newAbs)
	writeJSON(w, 200, saveResp{OK: true, Path: filepath.ToSlash(rel)})
}

func (s *Server) handleMove(w http.ResponseWriter, r *http.Request)      { s.relocate(w, r, true) }
func (s *Server) handleDuplicate(w http.ResponseWriter, r *http.Request) { s.relocate(w, r, false) }

// ---------- 工具函数 ----------

// safePath 把前端传来的相对路径收敛到数据目录内，只接受 .md。
func (s *Server) safePath(rel string) (string, string, error) {
	rel = strings.TrimSpace(strings.ReplaceAll(rel, "\\", "/"))
	rel = strings.TrimPrefix(rel, "/")
	if rel == "" {
		return "", "", fmt.Errorf("路径为空")
	}
	if !strings.HasSuffix(strings.ToLower(rel), ".md") {
		return "", "", fmt.Errorf("只处理 .md 文件")
	}
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || filepath.IsAbs(clean) || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || clean == ".." {
		return "", "", fmt.Errorf("非法路径")
	}
	rootAbs, err := filepath.Abs(s.Root)
	if err != nil {
		return "", "", err
	}
	abs := filepath.Join(rootAbs, clean)
	chk, err := filepath.Rel(rootAbs, abs)
	if err != nil || chk == ".." || strings.HasPrefix(chk, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("非法路径")
	}
	return abs, filepath.ToSlash(clean), nil
}

// safeDir 收敛分类目录名：只允许一层普通目录名。
func safeDir(id string) string {
	id = strings.ReplaceAll(id, "\\", "/")
	id = strings.Trim(id, "/")
	if i := strings.LastIndex(id, "/"); i >= 0 {
		id = id[i+1:]
	}
	if id == "" || id == "." || id == ".." {
		return "uncategorized"
	}
	return id
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
