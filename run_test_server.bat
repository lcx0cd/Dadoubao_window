@echo off
chcp 65001 >nul
echo.
echo ================================
echo    网络连接测试服务器
echo ================================
echo.
echo 正在启动测试服务器...
echo.
echo 请在手机浏览器中访问:
echo   http://192.168.2.183:3000
echo.
echo 如果能看到"连接测试成功"页面，
echo 则说明手机和电脑网络连接正常。
echo.
echo 按 Ctrl+C 可停止服务器
echo.
h:
cd /d "h:\doubao\Dadoubao_window"
go run test_server.go
echo.
echo 服务器已停止
pause