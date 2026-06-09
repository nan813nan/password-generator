#!/bin/bash
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

echo "========================================"
echo "  密码生成器 - 启动脚本 (Linux/macOS)"
echo "========================================"
echo ""

# 检测可用运行时，优先 Node.js
if command -v node &>/dev/null; then
    echo "[1/2] 启动 Node.js 后端服务 (端口 8080)..."
    cd "$SCRIPT_DIR/backend-js" && node server.js &
    BACKEND_PID=$!
elif command -v go &>/dev/null; then
    echo "[1/2] 启动 Go 后端服务 (端口 8080)..."
    cd "$SCRIPT_DIR/backend" && go run main.go &
    BACKEND_PID=$!
else
    echo "[错误] 未找到 Node.js 或 Go! 请安装其中之一后重试。"
    echo "   Node.js: https://nodejs.org"
    echo "   Go:      https://go.dev/dl"
    exit 1
fi

echo "后端 PID: $BACKEND_PID"
sleep 2

echo "[2/2] 打开前端页面..."
if command -v xdg-open &>/dev/null; then
    xdg-open "$SCRIPT_DIR/frontend/index.html"
elif command -v open &>/dev/null; then
    open "$SCRIPT_DIR/frontend/index.html"
else
    echo "请在浏览器中打开: $SCRIPT_DIR/frontend/index.html"
fi

echo ""
echo "========================================"
echo "  启动完成!"
echo "  后端 API: http://localhost:8080"
echo "  按 Ctrl+C 停止后端服务"
echo "========================================"

wait $BACKEND_PID 2>/dev/null
