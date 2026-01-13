package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	// 确保web/static目录存在
	staticDir := "./web/static"
	if _, err := os.Stat(staticDir); os.IsNotExist(err) {
		fmt.Printf("警告: 目录 %s 不存在\n", staticDir)
		return
	}

	// 设置路由
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// 记录请求
		fmt.Printf("收到HTTP请求: %s from %s\n", r.URL.Path, r.RemoteAddr)

		// 确保路径安全
		filePath := filepath.Join("./web/static", r.URL.Path)

		// 防止路径遍历
		rel, err := filepath.Rel("./web/static", filePath)
		if err != nil || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		// 如果请求根路径，返回index.html
		if r.URL.Path == "/" || r.URL.Path == "" {
			http.ServeFile(w, r, "./web/static/index.html")
		} else {
			http.ServeFile(w, r, filePath)
		}
	})

	fmt.Println("🔧 Simple Server 启动中...")
	fmt.Println("📱 请在手机浏览器中访问: http://192.168.2.183:8767")
	fmt.Println("📋 服务器将显示所有传入请求的信息")
	fmt.Println(" '^C' 停止服务器")

	log.Fatal(http.ListenAndServe(":8767", nil))
}
