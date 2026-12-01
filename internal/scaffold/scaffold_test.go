package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hint/internal/store"
)

func TestID(t *testing.T) {
	cases := map[string]string{
		"sqlmap":         "sqlmap",
		"BloodHound":     "bloodhound",
		"impacket-suite": "impacket-suite",
		"crack map exec": "crack-map-exec",
		"云原生":            "",
		"  ":             "",
	}
	for in, want := range cases {
		got := ID(in, "")
		if want == "" {
			if got != "" {
				t.Errorf("ID(%q) 应当推不出来，实际 %q", in, got)
			}
			continue
		}
		if got != want {
			t.Errorf("ID(%q) = %q, 期望 %q", in, got, want)
		}
	}
	if got := ID("云原生", "cat3"); got != "cat3" {
		t.Errorf("非 ASCII 名字应当退回 fallback，实际 %q", got)
	}
}

// 生成的骨架必须能被程序直接识别成「三段齐全」的条目
func TestTemplateIsLoadable(t *testing.T) {
	body := Template("../../data", "demo", "一句话描述", "recon")
	if strings.Contains(body, "{{") {
		t.Fatalf("占位符没替换干净:\n%s", body)
	}
	dir := t.TempDir()
	sub := filepath.Join(dir, "recon")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "demo.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := store.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	tl := s.Find("demo")
	if tl == nil {
		t.Fatal("生成的骨架没被识别成条目")
	}
	if !tl.HasHelp || !tl.HasExamples || !tl.HasNotes {
		t.Fatalf("三段不齐: help=%v examples=%v notes=%v", tl.HasHelp, tl.HasExamples, tl.HasNotes)
	}
	if tl.Summary != "一句话描述" {
		t.Fatalf("summary 没写进去: %q", tl.Summary)
	}
	if tl.Category != "recon" {
		t.Fatalf("分类不对: %q", tl.Category)
	}
}

// 没填描述时不应该留下半截的 `summary:` 行
func TestTemplateWithoutSummary(t *testing.T) {
	body := Template("../../data", "demo", "", "recon")
	for _, ln := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(ln), "summary:") {
			fields := strings.SplitN(ln, ":", 2)
			if strings.TrimSpace(fields[1]) == "" {
				t.Fatalf("留下了空的 summary 行: %q", ln)
			}
		}
	}
}
