package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"voicebridge-gui/internal/clipboard"
	"voicebridge-gui/internal/keyboard"
	"voicebridge-gui/internal/network"
	"voicebridge-gui/internal/qrcode"
	"voicebridge-gui/internal/server"
)

type ServerManager struct {
	port     int
	isActive bool
}

func main() {
	// 加载配置
	config, err := LoadConfig()
	if err != nil {
		log.Printf("加载配置失败: %v, 使用默认配置", err)
		config = &Config{Port: 5767}
	}

	sm := &ServerManager{
		port:     config.Port,
		isActive: false,
	}

	// 显示启动信息
	fmt.Println("VoiceBridge (大豆包) - 图形界面版")
	fmt.Printf("当前端口: %d\n", sm.port)
	fmt.Println("可用命令:")
	fmt.Println("  - 输入 'start' 启动服务")
	fmt.Println("  - 输入 'stop' 停止服务")
	fmt.Println("  - 输入 'port <number>' 更改端口")
	fmt.Println("  - 输入 'status' 查看状态")
	fmt.Println("  - 输入 'qr' 重新生成二维码")
	fmt.Println("  - 输入 'quit' 退出程序")
	fmt.Println()

	// 简单的命令行界面
	for {
		var input string
		fmt.Print("> ")
		fmt.Scanln(&input)

		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		cmd := strings.ToLower(parts[0])

		switch cmd {
		case "start":
			sm.startServer()
		case "stop":
			sm.stopServer()
		case "status":
			sm.showStatus()
		case "qr":
			sm.generateQR()
		case "quit", "exit":
			fmt.Println("正在退出...")
			return
		case "port":
			if len(parts) >= 2 {
				newPort, err := strconv.Atoi(parts[1])
				if err != nil || newPort < 1024 || newPort > 65535 {
					fmt.Println("请输入有效的端口号 (1024-65535)")
					continue
				}

				if sm.isActive {
					fmt.Println("请先停止服务，再更改端口")
					continue
				}

				sm.port = newPort
				config.Port = newPort
				err = config.Save()
				if err != nil {
					fmt.Printf("保存配置失败: %v\n", err)
				} else {
					fmt.Printf("端口已更改为: %d\n", newPort)
				}
			} else {
				fmt.Printf("当前端口: %d\n", sm.port)
			}
		default:
			fmt.Println("未知命令。可用命令: start, stop, status, port, qr, quit")
		}
	}
}

func (sm *ServerManager) startServer() {
	if sm.isActive {
		fmt.Println("服务已在运行中")
		return
	}

	ip, err := network.GetLocalIP()
	if err != nil {
		log.Println("获取IP失败:", err)
		fmt.Println("获取IP失败")
		return
	}

	url := fmt.Sprintf("http://%s:%d", ip, sm.port)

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

	// 静态文件服务 - 使用文件系统方式
	fs := http.FileServer(http.Dir("./web/static/"))
	http.Handle("/", fs)
	http.HandleFunc("/ws", wsHandler.HandleWebSocket)

	// 生成二维码
	sm.generateQR()

	// 更新状态
	sm.isActive = true
	fmt.Printf("✅ 服务已在端口 %d 上启动\n", sm.port)
	fmt.Printf("🌐 访问地址: %s\n", url)

	// 启动服务器
	go func() {
		address := fmt.Sprintf("0.0.0.0:%d", sm.port)
		log.Printf("🌐 HTTP 服务器运行在 %s\n", address)
		if err := http.ListenAndServe(address, nil); err != nil {
			log.Printf("❌ 服务器启动失败: %v\n", err)
			sm.isActive = false
		}
	}()
}

func (sm *ServerManager) stopServer() {
	if !sm.isActive {
		fmt.Println("服务未在运行")
		return
	}

	sm.isActive = false
	fmt.Println("✅ 服务已停止")
}

func (sm *ServerManager) showStatus() {
	if sm.isActive {
		fmt.Printf("状态: 运行中 (端口 %d)\n", sm.port)
	} else {
		fmt.Printf("状态: 已停止 (端口 %d)\n", sm.port)
	}
}

func (sm *ServerManager) generateQR() {
	ip, err := network.GetLocalIP()
	if err != nil {
		fmt.Println("获取IP失败:", err)
		return
	}

	url := fmt.Sprintf("http://%s:%d", ip, sm.port)

	qrData, err := qrcode.GeneratePNG(url, 256)
	if err != nil {
		fmt.Println("生成二维码失败:", err)
		return
	}

	// 保存二维码到文件
	qrFile := fmt.Sprintf("voicebridge_qr_port_%d.png", sm.port)
	err = os.WriteFile(qrFile, qrData, 0644)
	if err != nil {
		fmt.Println("保存二维码失败:", err)
		return
	}

	fmt.Printf("✅ 二维码已保存到: %s\n", qrFile)

	// 尝试打开二维码文件（在Windows上）
	if runtime.GOOS == "windows" {
		exec.Command("cmd", "/c", "start", qrFile).Run()
	} else if runtime.GOOS == "darwin" {
		exec.Command("open", qrFile).Run()
	} else {
		exec.Command("xdg-open", qrFile).Run()
	}
}
