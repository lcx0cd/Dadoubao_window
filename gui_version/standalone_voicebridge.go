package main

import (
	"encoding/json"
	"fmt"
	"image"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/micmonay/keybd_event"
	"github.com/skip2/go-qrcode"
	goclipboard "golang.design/x/clipboard"
)

// 配置结构
type Config struct {
	Port int `json:"port"`
}

func LoadConfig() (*Config, error) {
	data, err := os.ReadFile("config.json")
	if err != nil {
		// 如果配置文件不存在，返回默认配置
		return &Config{Port: 5767}, nil
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (c *Config) Save() error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile("config.json", data, 0644)
}

// 网络功能
func GetLocalIP() (string, error) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "", err
	}

	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				ip := ipnet.IP.String()
				// 过滤内网 IP
				if strings.HasPrefix(ip, "192.168.") ||
					strings.HasPrefix(ip, "10.") ||
					strings.HasPrefix(ip, "172.") {
					return ip, nil
				}
			}
		}
	}
	return "127.0.0.1", nil
}

// 二维码生成
func GenerateQR(url string, size int) (image.Image, error) {
	qr, err := qrcode.New(url, qrcode.Medium)
	if err != nil {
		return nil, err
	}
	return qr.Image(size), nil
}

func GeneratePNG(url string, size int) ([]byte, error) {
	return qrcode.Encode(url, qrcode.Medium, size)
}

// 剪贴板功能
func InitClipboard() error {
	return goclipboard.Init()
}

func WriteText(text string) {
	goclipboard.Write(goclipboard.FmtText, []byte(text))
}

// 键盘功能
func SimulatePaste() error {
	kb, err := keybd_event.NewKeyBonding()
	if err != nil {
		return err
	}

	// 设置 V 键
	kb.SetKeys(keybd_event.VK_V)

	if runtime.GOOS == "darwin" {
		// Mac: Cmd+V
		kb.HasSuper(true)
	} else {
		// Windows/Linux: Ctrl+V
		kb.HasCTRL(true)
	}

	// Linux 需要等待 uinput 准备
	if runtime.GOOS == "linux" {
		time.Sleep(2 * time.Second)
	}

	return kb.Launching()
}

func SimulateEnter() error {
	kb, err := keybd_event.NewKeyBonding()
	if err != nil {
		return err
	}

	kb.SetKeys(keybd_event.VK_ENTER)

	// Linux 需要等待 uinput 准备
	if runtime.GOOS == "linux" {
		time.Sleep(2 * time.Second)
	}

	return kb.Launching()
}

// WebSocket消息结构
type Message struct {
	Type      string `json:"type"`
	Payload   string `json:"payload,omitempty"`
	AutoEnter bool   `json:"autoEnter,omitempty"`
	Success   bool   `json:"success,omitempty"`
}

// WebSocket处理器
type Handler struct {
	OnTextReceived func(text string, autoEnter bool)
	OnConnect      func()
	OnDisconnect   func()

	connMu sync.Mutex
	conn   *websocket.Conn
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源（局域网内）
	},
}

func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade failed:", err)
		return
	}

	h.connMu.Lock()
	h.conn = conn
	h.connMu.Unlock()

	defer func() {
		conn.Close()
		h.connMu.Lock()
		h.conn = nil
		h.connMu.Unlock()
		if h.OnDisconnect != nil {
			h.OnDisconnect()
		}
	}()

	log.Println("📱 手机已连接:", r.RemoteAddr)
	if h.OnConnect != nil {
		h.OnConnect()
	}

	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			log.Println("连接断开:", err)
			break
		}

		var msg Message
		if err := json.Unmarshal(msgBytes, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "text":
			if msg.Payload != "" && h.OnTextReceived != nil {
				h.OnTextReceived(msg.Payload, msg.AutoEnter)
			}
			// 发送确认
			response := Message{Type: "ack", Success: true}
			conn.WriteJSON(response)

		case "ping":
			conn.WriteJSON(Message{Type: "pong"})
		}
	}
}

// 服务器管理器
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

	ip, err := GetLocalIP()
	if err != nil {
		log.Println("获取IP失败:", err)
		fmt.Println("获取IP失败")
		return
	}

	url := fmt.Sprintf("http://%s:%d", ip, sm.port)

	// 初始化剪贴板
	if err := InitClipboard(); err != nil {
		log.Println("⚠️  剪贴板初始化失败:", err)
		log.Println("   程序将继续运行，但粘贴功能可能不可用")
	}

	// WebSocket 处理器
	wsHandler := &Handler{
		OnTextReceived: func(text string, autoEnter bool) {
			log.Printf("📝 收到文字: %s (自动回车: %v)\n", text, autoEnter)
			WriteText(text)
			time.Sleep(50 * time.Millisecond) // 等待剪贴板写入
			if err := SimulatePaste(); err != nil {
				log.Println("⚠️  粘贴失败:", err)
			} else {
				log.Println("✅ 已粘贴到光标位置")
			}
			// 自动回车
			if autoEnter {
				time.Sleep(30 * time.Millisecond)
				if err := SimulateEnter(); err != nil {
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
	http.Handle("/", http.FileServer(http.Dir("./web/static/")))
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
	ip, err := GetLocalIP()
	if err != nil {
		fmt.Println("获取IP失败:", err)
		return
	}

	url := fmt.Sprintf("http://%s:%d", ip, sm.port)

	qrData, err := GeneratePNG(url, 256)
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
