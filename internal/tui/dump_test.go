package tui

// 开发辅助：把三种屏幕各画一帧打到终端，用来肉眼检查排版。
// 用法：HINT_DUMP=1 go test ./internal/tui -run TestDumpFrame -v

import (
	"bufio"
	"fmt"
	"os"
	"testing"

	"hint/internal/render"
	"hint/internal/store"
	"hint/internal/theme"
)

func TestDumpFrame(t *testing.T) {
	if os.Getenv("HINT_DUMP") == "" {
		t.Skip()
	}
	theme.NoColor = true
	st, err := store.Load("../../data")
	if err != nil {
		t.Fatal(err)
	}
	a := &App{st: st, out: bufio.NewWriter(os.Stdout)}
	a.W, a.H = 98, 24
	for _, sc := range []int{scrCats, scrTools, scrDetail} {
		a.screen = sc
		if sc == scrTools {
			a.tools = st.Cats[0].Tools
		}
		if sc == scrDetail {
			a.d = detailState{tool: st.Find("nmap"), tab: render.SecHelp}
		}
		fmt.Printf("\n======== frame screen=%d ========\n", sc)
		for _, ln := range a.build() {
			fmt.Println("|" + ln)
		}
	}
}
