@echo off
setlocal
cd /d "%~dp0"
set GOOS=windows
set CGO_ENABLED=0
set GOARCH=amd64
go build -trimpath -ldflags="-s -w -H=windowsgui" -o NetAnalystic-3.0.0-Community-RC2.1-x64.exe . || exit /b 1
endlocal
