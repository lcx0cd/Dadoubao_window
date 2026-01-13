@echo off
cd /d "%~dp0\gui_version"
echo Building VoiceBridge GUI...
go build -o ../VoiceBridge_GUI.exe gui_voicebridge.go
if %ERRORLEVEL% EQU 0 (
    echo Build successful!
    echo You can now run VoiceBridge_GUI.exe
) else (
    echo Build failed!
)
pause