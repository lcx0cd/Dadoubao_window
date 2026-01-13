VoiceBridge GUI版本使用说明
==========================

GUI版本有两种实现：
1. Fyne GUI版本 (gui_voicebridge.go) - 现代化的图形界面
2. 命令行交互版本 (standalone_voicebridge.go) - 功能相同但使用命令行界面

## 运行方式

### 1. Fyne GUI版本（推荐但需要额外安装）
要运行Fyne GUI版本，您需要安装TDM-GCC或MinGW-w64，因为Fyne需要CGO支持：

1. 下载并安装TDM-GCC: https://jmeubank.github.io/tdm-gcc/
2. 安装后重新运行: run_gui_voicebridge.bat

### 2. 命令行交互版本（推荐当前使用）
直接运行: run_standalone_voicebridge.bat

启动后，程序会显示：
- 当前端口（默认5767）
- 可用命令列表

使用方法：
1. 输入 "start" 启动服务
2. 程序会自动生成二维码并保存到文件
3. 用手机扫描二维码访问语音输入界面
4. 手机上输入的文字会自动传输到电脑光标位置

## 可用命令
- start: 启动服务
- stop: 停止服务
- port <number>: 更改端口
- status: 查看状态
- qr: 重新生成二维码
- quit: 退出程序

## 功能特点
- 手机语音输入，文字自动传输到电脑
- 支持自动粘贴到光标位置
- 支持自动回车发送
- 可自定义端口
- 二维码快速连接