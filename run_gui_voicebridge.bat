@echo off
cd /d "%~dp0\gui_version"
echo Starting VoiceBridge GUI...
go run gui_voicebridge.go
pause