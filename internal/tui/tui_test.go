package tui

import (
	"bufio"
	"io"
	"testing"

	"hint/internal/render"
	"hint/internal/store"
	"hint/internal/width"
)

func newApp(t *testing.T) *App {
	t.Helper()
	st, err := store.Load("../../data")
	if err != nil {
		t.Fatalf("加载数据失败: %v", err)
	}
	return &App{st: st, out: bufio.NewWriter(io.Discard)}
}

// 每种屏幕、每种窗口尺寸下都应该画得出来，且不超宽。
func TestBuildAllScreens(t *testing.T) {
	a := newApp(t)
	sizes := [][2]int{{100, 30}, {60, 20}, {40, 12}, {160, 50}, {30, 8}}
	for _, sz := range sizes {
		a.W, a.H = sz[0]-1, sz[1]
		if a.W < 39 {
			a.W = 39
		}
		for _, sc := range []int{scrCats, scrTools, scrDetail} {
			a.screen = sc
			if sc == scrTools && len(a.st.Cats) > 0 {
				a.tools = a.st.Cats[0].Tools
			}
			if sc == scrDetail && len(a.st.Tools) > 0 {
				a.d = detailState{tool: a.st.Tools[0], tab: render.SecAll}
			}
			lines := a.build()
			if len(lines) != a.H {
				t.Fatalf("size=%v screen=%d 行数=%d 期望=%d", sz, sc, len(lines), a.H)
			}
			for i, ln := range lines {
				if w := width.Visible(ln); w > a.W {
					t.Fatalf("size=%v screen=%d 第%d行超宽: %d > %d\n%s", sz, sc, i, w, a.W, ln)
				}
			}
		}
	}
}

// 每个工具的四类段落都要能渲染出内容。
func TestDetailSections(t *testing.T) {
	a := newApp(t)
	a.W, a.H = 99, 30
	a.screen = scrDetail
	for _, tl := range a.st.Tools {
		for _, sec := range []int{render.SecHelp, render.SecExamples, render.SecNotes, render.SecAll} {
			a.d = detailState{tool: tl, tab: sec}
			lines := a.build()
			if len(lines) != a.H {
				t.Fatalf("%s 段落%d 行数不对", tl.Name, sec)
			}
		}
	}
}
