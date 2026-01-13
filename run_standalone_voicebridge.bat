@echo off
cd /d "%~dp0\gui_version"
echo Starting VoiceBridge Standalone Version...
go run standalone_voicebridge.go
pause