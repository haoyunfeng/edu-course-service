#!/bin/bash

# 调试服务器脚本
# 使用 delve 调试器启动服务器

echo "Starting server with debugger (delve)..."

# 检查 delve 是否安装
if ! command -v dlv &> /dev/null; then
    echo "delve not found, installing..."
    go install github.com/go-delve/delve/cmd/dlv@latest
fi

# 启动调试器
dlv debug main.go --listen=:2345 --headless=false --api-version=2
