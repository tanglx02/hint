package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"hint/internal/theme"
	"hint/internal/web"
)

// hint --web：起一个只监听本机的网页编辑器，方便大量录入。
func cmdWeb(o *options, root string) int {
	port := o.port
	if port == 0 {
		port = 7788
	}
	srv := web.New(root)
	if err := srv.Listen(port); err != nil {
		fmt.Fprintln(os.Stderr, "hint: 启动失败: "+err.Error())
		return 1
	}

	fmt.Println()
	fmt.Printf("  %s 网页编辑器已启动\n", theme.Green.Sprint("✓"))
	fmt.Printf("  %s\n", theme.BoldCyan.Sprint(srv.URL()))
	fmt.Printf("  %s\n", theme.Dim.Sprint("数据目录  "+root))
	fmt.Println()
	fmt.Println(theme.Dim.Sprint("  只监听 127.0.0.1，不对外网开放；Ctrl+C 停止。"))
	fmt.Println(theme.Dim.Sprint("  浏览器打开上面那个地址，改完回终端跑 hint save 提交。"))
	fmt.Println()

	if err := srv.Serve(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, "hint: "+err.Error())
		return 1
	}
	return 0
}
