package main

import (
	"embed"
	"fmt"
	"image/png"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	qrc "github.com/skip2/go-qrcode"
	"voicebridge/internal/clipboard"
	"voicebridge/internal/keyboard"
	"voicebridge/internal/network"
	"voicebridge/internal/qrcode"
	"voicebridge/internal/server"
)

//go:embed web/static/*
var staticFiles embed.FS

const port = 8765

// clearScreen 清屏
func clearScreen() {
	if runtime.GOOS == "windows" {
		fmt.Print("\033[2J\033[H")
	} else {
		fmt.Print("\033[2J\033[H")
	}
}

// 颜色代码
const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorPurple = "\033[35m"
	colorCyan   = "\033[36m"
	colorWhite  = "\033[37m"
	colorBold   = "\033[1m"
)

// printFancyStartup 打印花哨的启动界面
func printFancyStartup(url string, ip string, port int) {
	fmt.Println()
	
	// ASCII 艺术字 - 大豆包
	fmt.Println(colorCyan + colorBold + "╔═══════════════════════════════════════════════════════════════════╗" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorYellow + "                                                                   " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorYellow + colorBold + "        ██████╗  █████╗ ██████╗  ██████╗ ██╗   ██╗              " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorYellow + colorBold + "        ██╔══██╗██╔══██╗██╔══██╗██╔═══██╗██║   ██║              " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorYellow + colorBold + "        ██║  ██║███████║██║  ██║██║   ██║██║   ██║              " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorYellow + colorBold + "        ██║  ██║██╔══██║██║  ██║██║   ██║██║   ██║              " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorYellow + colorBold + "        ██████╔╝██║  ██║██████╔╝╚██████╔╝╚██████╔╝              " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorYellow + colorBold + "        ╚═════╝ ╚═╝  ╚═╝╚═════╝  ╚═════╝  ╚═════╝               " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorGreen + "                      大豆包 语音输入桥接工具                       " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "║" + colorReset + colorYellow + "                                                                   " + colorCyan + colorBold + "║" + colorReset)
	fmt.Println(colorCyan + colorBold + "╚═══════════════════════════════════════════════════════════════════╝" + colorReset)
	fmt.Println()
	
	// 生成 ASCII 二维码
	asciiQR, err := qrc.New(url, qrc.Medium)
	if err == nil {
		qrString := asciiQR.ToSmallString(false)
		fmt.Println(colorGreen + "┌─────────────────────────────────────┐" + colorReset)
		fmt.Println(colorGreen + "│" + colorWhite + "  📱 扫描二维码连接手机端            " + colorGreen + "│" + colorReset)
		fmt.Println(colorGreen + "└─────────────────────────────────────┘" + colorReset)
		fmt.Println()
		fmt.Println(colorWhite + qrString + colorReset)
	} else {
		fmt.Println(colorRed + "⚠️  ASCII二维码生成失败" + colorReset)
	}
	
	fmt.Println()
	fmt.Println(colorPurple + "┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓" + colorReset)
	fmt.Println(colorPurple + "┃" + colorBold + "  🚀 服务状态: " + colorGreen + "运行中" + colorReset + colorPurple + "                                                  ┃" + colorReset)
	fmt.Println(colorPurple + "┣━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┫" + colorReset)
	fmt.Printf(colorPurple+"┃"+colorReset+"  🌐 访问地址: "+colorCyan+colorBold+"%-50s"+colorReset+colorPurple+"┃"+colorReset+"\n", url)
	fmt.Printf(colorPurple+"┃"+colorReset+"  💻 本机 IP:  "+colorYellow+"%-50s"+colorReset+colorPurple+"┃"+colorReset+"\n", ip)
	fmt.Printf(colorPurple+"┃"+colorReset+"  🔌 端口号:   "+colorYellow+"%-50d"+colorReset+colorPurple+"┃"+colorReset+"\n", port)
	fmt.Println(colorPurple + "┣━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┫" + colorReset)
	fmt.Println(colorPurple + "┃" + colorReset + "  📝 使用说明:                                                      " + colorPurple + "┃" + colorReset)
	fmt.Println(colorPurple + "┃" + colorReset + "     1️⃣  确保手机和电脑在同一局域网                               " + colorPurple + "┃" + colorReset)
	fmt.Println(colorPurple + "┃" + colorReset + "     2️⃣  手机扫描上方二维码打开网页                               " + colorPurple + "┃" + colorReset)
	fmt.Println(colorPurple + "┃" + colorReset + "     3️⃣  光标放在需要输入的位置                                   " + colorPurple + "┃" + colorReset)
	fmt.Println(colorPurple + "┃" + colorReset + "     4️⃣  在手机上语音输入,文字自动粘贴到电脑                      " + colorPurple + "┃" + colorReset)
	fmt.Println(colorPurple + "┣━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┫" + colorReset)
	fmt.Println(colorPurple + "┃" + colorReset + "  📷 二维码图片已保存: " + colorGreen + "voicebridge-qr.png" + colorReset + "                       " + colorPurple + "┃" + colorReset)
	fmt.Println(colorPurple + "┃" + colorReset + "  🔧 WebSocket端口: " + colorYellow + "8765" + colorReset + colorPurple + "                                             ┃" + colorReset)
	fmt.Println(colorPurple + "┃" + colorReset + "  ⌨️  退出: " + colorRed + "Ctrl+C" + colorReset + colorPurple + "                                                       ┃" + colorReset)
	fmt.Println(colorPurple + "┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛" + colorReset)
	fmt.Println()
	fmt.Println(colorCyan + "━━━━━━━━━━━━━━━━━━━━━━━━━ 日志输出 ━━━━━━━━━━━━━━━━━━━━━━━━━" + colorReset)
	fmt.Println()
}

func main() {
	log.SetFlags(log.Ltime)
	log.Println("🚀 VoiceBridge 启动中...")

	// 初始化剪贴板
	if err := clipboard.Init(); err != nil {
		log.Println("⚠️  剪贴板初始化失败:", err)
		log.Println("   程序将继续运行，但粘贴功能可能不可用")
	}

	// 获取本机 IP
	ip, err := network.GetLocalIP()
	if err != nil {
		log.Fatal("❌ 获取 IP 失败:", err)
	}
	url := fmt.Sprintf("http://%s:%d", ip, port)

	// WebSocket 处理器
	wsHandler := &server.Handler{
		OnTextReceived: func(text string, autoEnter bool) {
			log.Printf("📝 收到文字: %s (自动回车: %v)\n", text, autoEnter)
			clipboard.WriteText(text)
			time.Sleep(50 * time.Millisecond) // 等待剪贴板写入
			if err := keyboard.SimulatePaste(); err != nil {
				log.Println("⚠️  粘贴失败:", err)
			} else {
				log.Println("✅ 已粘贴到光标位置")
			}
			// 自动回车
			if autoEnter {
				time.Sleep(30 * time.Millisecond)
				if err := keyboard.SimulateEnter(); err != nil {
					log.Println("⚠️  回车失败:", err)
				} else {
					log.Println("↵ 已自动回车")
				}
			}
		},
		OnConnect: func() {
			log.Println("📱 手机已连接")
		},
		OnDisconnect: func() {
			log.Println("📱 手机已断开")
		},
	}

	// 静态文件服务
	staticFS, err := fs.Sub(staticFiles, "web/static")
	if err != nil {
		log.Fatal("❌ 静态文件加载失败:", err)
	}

	// 路由
	http.Handle("/", http.FileServer(http.FS(staticFS)))
	http.HandleFunc("/ws", wsHandler.HandleWebSocket)

	// 生成并保存二维码
	qrImg, err := qrcode.Generate(url, 256)
	if err != nil {
		log.Println("⚠️  二维码生成失败:", err)
	} else {
		// 保存到临时文件
		qrFile := "voicebridge-qr.png"
		f, err := os.Create(qrFile)
		if err == nil {
			png.Encode(f, qrImg)
			f.Close()
			log.Printf("📷 二维码已保存: %s\n", qrFile)
		}
	}

	// 清屏并打印花哨的启动界面
	clearScreen()
	printFancyStartup(url, ip, port)

	// 优雅退出
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		fmt.Println("\n👋 正在退出...")
		os.Exit(0)
	}()

	// 启动服务器
	log.Printf("🌐 HTTP 服务器运行在 :%d\n", port)
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
		log.Fatal("❌ 服务器启动失败:", err)
	}
}
