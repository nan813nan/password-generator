@echo off
chcp 65001 >nul
echo ========================================
echo   密码生成器 - 启动脚本 (Windows)
echo ========================================
echo.

:: 检测可用运行时，优先 Node.js
where node >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    echo [1/2] 启动 Node.js 后端服务 (端口 8080)...
    start "密码生成器-后端" cmd /c "cd /d %~dp0backend-js && node server.js"
    goto :frontend
)

where go >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    echo [1/2] 启动 Go 后端服务 (端口 8080)...
    start "密码生成器-后端" cmd /c "cd /d %~dp0backend && go run main.go"
    goto :frontend
)

echo [错误] 未找到 Node.js 或 Go! 请安装其中之一后重试。
echo    Node.js: https://nodejs.org
echo    Go:      https://go.dev/dl
pause
exit /b 1

:frontend
:: 等待后端启动
echo 等待后端服务启动...
timeout /t 2 /nobreak >nul

:: 打开前端页面
echo [2/2] 打开前端页面...
start "" "%~dp0frontend\index.html"

echo.
echo ========================================
echo   启动完成!
echo   后端 API: http://localhost:8080
echo   前端页面已在浏览器中打开
echo   关闭后端命令行窗口以停止服务
echo ========================================
pause
