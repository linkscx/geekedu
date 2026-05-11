#!/bin/bash

# 开发模式启动脚本 - Frontend

# 加载环境变量
set -a
source ../deploy/.env.dev
set +a

echo "=========================================="
echo "启动 Frontend (开发模式)"
echo "=========================================="
echo "API代理: http://localhost:8080"
echo "=========================================="

# 启动开发服务器
npm run dev
