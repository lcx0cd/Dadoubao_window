@echo off
chcp 65001 >nul
echo.
echo ================================
echo   VoiceBridge (大豆包) 启动中...
echo ================================
echo.
echo 请确保您已完成以下设置：
echo 1. 电脑和手机连接到同一WiFi网络
echo 2. 防火墙已允许8765端口访问
echo.
echo 服务器将在 http://192.168.2.183:8765 上运行
echo.
echo 正在启动服务器...
echo.
h:
cd /d "h:\doubao\Dadoubao_window"
voicebridge.exe
echo.
echo 服务器已停止运行
pause