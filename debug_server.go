package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// 简单的调试处理器，显示请求信息
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("收到请求: %s %s from %s\n", r.Method, r.URL.Path, r.RemoteAddr)

		// 设置CORS头部以允许跨域请求
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// 返回基本的HTML页面用于测试
		html := `
<!DOCTYPE html>
<html>
<head>
    <title>Debug Test Page</title>
    <meta charset="utf-8">
    <style>
        body {
            font-family: Arial, sans-serif;
            padding: 20px;
            background-color: #f8f9fa;
        }
        .info {
            background: white;
            padding: 20px;
            border-radius: 8px;
            box-shadow: 0 2px 4px rgba(0,0,0,0.1);
            margin-bottom: 20px;
        }
        .request-info {
            background: #e9ecef;
            padding: 15px;
            border-radius: 4px;
            font-family: monospace;
            white-space: pre-wrap;
        }
    </style>
</head>
<body>
    <h1>✅ Debug页面</h1>
    <div class="info">
        <p>如果能看到这个页面，说明HTTP访问是正常的。</p>
        <p>下面是关于您请求的信息：</p>
    </div>
    <div class="request-info">
REQUEST_METHOD: %s
REQUEST_URI: %s
REMOTE_ADDR: %s
USER_AGENT: %s
    </div>
    <p>现在请尝试访问原来的VoiceBridge页面。</p>
</body>
</html>
`
		fmt.Fprintf(w, html, r.Method, r.URL.Path, r.RemoteAddr, r.UserAgent())
	})

	fmt.Println("🔧 调试服务器启动中...")
	fmt.Println("📱 请在手机浏览器中访问: http://192.168.2.183:8766")
	fmt.Println("📋 服务器将显示所有传入请求的信息")
	fmt.Println(" '^C' 停止服务器")

	log.Fatal(http.ListenAndServe(":8766", nil))
}
