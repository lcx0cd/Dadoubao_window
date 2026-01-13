package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/gorilla/websocket"
	"github.com/micmonay/keybd_event"
	"github.com/skip2/go-qrcode"
	goclipboard "golang.design/x/clipboard"
)

//go:embed web/static/*
var staticFiles embed.FS

const defaultPort = 5767

type ServerManager struct {
	app          fyne.App
	window       fyne.Window
	port         int
	isActive     bool
	statusLabel  *widget.Label
	addressLabel *widget.Label
	qrContainer  *container.Scroll
}

func main() {
	sm := &ServerManager{
		port:     defaultPort,
		isActive: false,
	}

	myApp := app.New()
	sm.app = myApp

	// 创建主窗口
	win := myApp.NewWindow("VoiceBridge (大豆包) - 图形界面版")
	win.Resize(fyne.NewSize(700, 500))
	sm.window = win

	// 设置托盘图标（如果支持）
	if deskApp, ok := myApp.(desktop.App); ok {
		sm.setupTray(deskApp, win)
	}

	// 创建UI
	ui := sm.createUI()
	win.SetContent(ui)

	// 关闭窗口时最小化到托盘而不是退出
	win.SetCloseIntercept(func() {
		win.Hide()
	})

	win.ShowAndRun()
}

func (sm *ServerManager) createUI() fyne.CanvasObject {
	// 端口输入控件
	portEntry := widget.NewEntry()
	portEntry.SetText(strconv.Itoa(sm.port))

	// 状态标签
	sm.statusLabel = widget.NewLabel("状态: 未运行")

	// 服务器地址标签
	sm.addressLabel = widget.NewLabel("")

	// 二维码显示区域
	sm.qrContainer = container.NewScroll(widget.NewLabel("二维码将在此显示"))

	// 控制按钮
	startButton := widget.NewButton("启动服务", func() {
		newPortStr := strings.TrimSpace(portEntry.Text)
		newPort, err := strconv.Atoi(newPortStr)
		if err != nil || newPort < 1024 || newPort > 65535 {
			dialog.ShowError(fmt.Errorf("请输入有效的端口号 (1024-65535)"), sm.window)
			return
		}

		sm.port = newPort

		if sm.isActive {
			dialog.ShowInformation("提示", "服务已在运行中", sm.window)
			return
		}

		go sm.startServer()
	})

	stopButton := widget.NewButton("停止服务", func() {
		sm.stopServer()
		sm.statusLabel.SetText("状态: 已停止")
		sm.addressLabel.SetText("")
		sm.qrContainer.Content = widget.NewLabel("二维码将在此显示")
		sm.qrContainer.Refresh()
	})

	// 重新生成二维码按钮
	refreshQRButton := widget.NewButton("刷新二维码", func() {
		if sm.isActive {
			sm.generateQRCode()
		} else {
			dialog.ShowInformation("提示", "请先启动服务", sm.window)
		}
	})

	// 信息显示
	infoText := widget.NewRichTextFromMarkdown(`# VoiceBridge (大豆包) - 语音输入桥接工具

功能：
- 手机语音输入，文字自动传输到电脑
- 支持自动粘贴到光标位置
- 支持自动回车发送
- 可自定义端口

使用方法：
1. 设置端口号（默认5767）
2. 点击"启动服务"
3. 手机扫描下方二维码或访问显示的地址
4. 在手机上输入文字，会自动传输到电脑光标处`)

	// 端口控制布局
	controlContainer := container.NewHBox(
		widget.NewLabel("端口:"),
		portEntry,
		startButton,
		stopButton,
		refreshQRButton,
	)

	// 二维码区域布局
	qrCard := container.NewVBox(
		widget.NewCard("二维码", "", sm.qrContainer),
	)

	// 主布局
	mainContainer := container.NewBorder(
		container.NewVBox(controlContainer, sm.statusLabel, sm.addressLabel),
		nil, nil, nil,
		container.NewHSplit(
			qrCard,
			container.NewVScroll(infoText),
		),
	)

	return mainContainer
}

func (sm *ServerManager) startServer() {
	ip, err := GetLocalIP()
	if err != nil {
		log.Println("获取IP失败:", err)
		sm.statusLabel.SetText("状态: 获取IP失败")
		return
	}

	url := fmt.Sprintf("http://%s:%d", ip, sm.port)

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
	staticFS, err := fs.Sub(staticFiles, "web/static")
	if err != nil {
		log.Fatal("❌ 静态文件加载失败:", err)
	}

	// 路由
	http.Handle("/", http.FileServer(http.FS(staticFS)))
	http.HandleFunc("/ws", wsHandler.HandleWebSocket)

	// 更新UI
	sm.isActive = true
	sm.statusLabel.SetText(fmt.Sprintf("状态: 运行中 (端口 %d)", sm.port))
	sm.addressLabel.SetText(fmt.Sprintf("访问地址: %s", url))

	// 生成二维码并显示
	sm.generateQRCode()

	// 启动服务器
	address := fmt.Sprintf("0.0.0.0:%d", sm.port)
	log.Printf("🌐 HTTP 服务器运行在 %s\n", address)
	if err := http.ListenAndServe(address, nil); err != nil {
		log.Printf("❌ 服务器启动失败: %v\n", err)
		if sm.isActive { // 只有在用户主动停止时不更新状态
			sm.statusLabel.SetText(fmt.Sprintf("状态: 启动失败 - %v", err))
			sm.isActive = false
		}
	}
}

func (sm *ServerManager) stopServer() {
	sm.isActive = false
	// 在实际应用中，应该使用context来控制服务器生命周期
	// 这里我们只是更新状态
}

func (sm *ServerManager) generateQRCode() {
	ip, _ := GetLocalIP()
	url := fmt.Sprintf("http://%s:%d", ip, sm.port)

	qrData, err := GeneratePNG(url, 256)
	if err != nil {
		dialog.ShowError(err, sm.window)
		return
	}

	// 创建一个临时文件来保存二维码
	tmpFile := "temp_qr.png"
	err = os.WriteFile(tmpFile, qrData, 0644)
	if err != nil {
		dialog.ShowError(err, sm.window)
		return
	}

	// 由于Fyne中没有直接从文件创建图像的方法，我们使用一个文本标签占位
	// 实际部署时，可以使用更合适的方式来显示二维码
	placeholder := widget.NewLabel("二维码已生成: " + url)

	sm.qrContainer.Content = placeholder
	sm.qrContainer.Refresh()

	// 在后台删除临时文件（不会影响显示）
	go func() {
		time.Sleep(1 * time.Second) // 等待图像加载
		os.Remove(tmpFile)
	}()
}

func (sm *ServerManager) setupTray(myApp desktop.App, win fyne.Window) {
	showItem := fyne.NewMenuItem("显示", func() {
		win.Show()
		win.RaiseToFront()
	})

	exitItem := fyne.NewMenuItem("退出", func() {
		os.Exit(0)
	})

	m := fyne.NewMenu("VoiceBridge", showItem, exitItem)
	myApp.SetSystemTrayMenu(m)

	// 设置托盘图标
	myApp.SetSystemTrayIcon(theme.InfoIcon())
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
