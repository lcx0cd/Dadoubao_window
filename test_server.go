package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// 简单的HTTP处理器
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `
		<!DOCTYPE html>
		<html>
		<head>
			<title>连接测试服务器</title>
			<meta charset="utf-8">
			<style>
				body {
					font-family: Arial, sans-serif;
					text-align: center;
					padding: 50px;
					background-color: #f0f8ff;
				}
				.container {
					max-width: 600px;
					margin: 0 auto;
					background: white;
					padding: 30px;
					border-radius: 10px;
					box-shadow: 0 0 10px rgba(0,0,0,0.1);
				}
				h1 {
					color: #2e7d32;
				}
				.status {
					margin: 20px 0;
					padding: 15px;
					background: #e8f5e9;
					border-radius: 5px;
					font-weight: bold;
				}
			</style>
		</head>
		<body>
			<div class="container">
				<h1>✅ 连接测试成功!</h1>
				<div class="status">
					<p>手机能够成功访问电脑上的Web服务器</p>
					<p>当前时间: <span id="time"></span></p>
				</div>
				<p>这个页面证明您的手机和电脑之间的网络连接是正常的。</p>
				<p>现在您可以返回VoiceBridge应用并尝试连接。</p>
			</div>
			<script>
				function updateTime() {
					document.getElementById('time').textContent = new Date().toLocaleString();
				}
				setInterval(updateTime, 1000);
				updateTime();
			</script>
		</body>
		</html>
		`)
	})

	fmt.Println("🔧 测试服务器启动中...")
	fmt.Println("📱 请在手机浏览器中访问: http://192.168.2.183:3000")
	fmt.Println("🔄 服务器运行在端口 3000")
	fmt.Println(" '^C' 停止服务器")

	log.Fatal(http.ListenAndServe(":3000", nil))
}