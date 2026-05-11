#!/bin/bash

# 开发模式启动脚本 - Logic Server

# 加载环境变量
set -a
source ../deploy/.env.dev
set +a

echo "=========================================="
echo "启动 Logic Server (开发模式)"
echo "=========================================="

# 启动服务
go mod tidy
go run main.go
