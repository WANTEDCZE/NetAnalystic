@echo off
setlocal
cd /d "%~dp0"
set GOOS=windows
set CGO_ENABLED=0
set GOARCH=amd64
go build -trimpath -ldflags="-s -w -H=windowsgui" -o NetAnalystic-2.2.1-Precision-x64.exe . || exit /b 1
endlocal
