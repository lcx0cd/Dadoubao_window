@echo off
chcp 65001 >nul
echo.
echo ================================
echo     VoiceBridge 网络诊断工具
echo ================================
echo.
echo 1. 当前网络配置:
ipconfig
echo.
echo 2. 防火墙规则检查:
netsh advfirewall firewall show rule name="VoiceBridge"
echo.
echo 3. 端口监听状态:
netstat -an | findstr :8765
echo.
echo 4. 请尝试以下操作解决手机访问问题：
echo    - 确保手机和电脑连接到同一个WiFi网络
echo    - 检查路由器是否启用了 AP 隔离功能，如有请关闭
echo    - 重启路由器和手机WiFi连接
echo.
echo 5. 如果问题仍然存在，请尝试：
echo    - 以管理员身份运行命令提示符
echo    - 执行以下命令重新创建防火墙规则：
echo      netsh advfirewall firewall add rule name="VoiceBridge" dir=in action=allow protocol=TCP localport=8765
echo.
echo 6. 测试访问地址：
echo    http://192.168.2.183:8765
echo    或使用电脑的其他IP地址（如果有）
echo.
echo 按任意键关闭此窗口...
pause >nul