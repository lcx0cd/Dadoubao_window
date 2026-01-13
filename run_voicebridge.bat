@echo off
chcp 65001 >nul
echo.
echo ================================
echo   VoiceBridge (大豆包) 启动中...
echo ================================
echo.
echo 请确保您已按照以下步骤操作：
echo 1. 已经以管理员身份运行过防火墙开放命令
echo 2. 或者已在防火墙中手动开放8765端口
echo.
echo 如果手机无法访问，请先运行防火墙开放命令：
echo 以管理员身份运行CMD，执行：
echo netsh advfirewall firewall add rule name="VoiceBridge" dir=in action=allow protocol=TCP localport=8765
echo.
echo 本程序将在8765端口启动服务器
echo 请将电脑和手机连接到同一WiFi网络
echo.
pause
cd /d "%~dp0"
go run main.go
pause