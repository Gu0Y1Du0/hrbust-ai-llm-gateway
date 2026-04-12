#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

cd "$PROJECT_DIR"

# 检查env文件
if [ ! -f ".env" ]; then
    if [ -f ".env.template" ]; then
        echo "[INFO] .env not found, creating from .env.template..."
        cp .env.template .env
        echo "[WARN] Please edit .env and fill in required values"
    else
        echo "[WARN] .env not found and no .env.template present"
    fi
fi

# 检查coze-studio服务是否运行
if ! docker ps --filter "name=hrbust-web" --filter "status=running" | grep -q hrbust-web 2>/dev/null || \
   ! docker ps --filter "name=hrbust-server" --filter "status=running" | grep -q hrbust-server 2>/dev/null; then
    echo "[WARN] hrbust-web or hrbust-server is not running. Please ensure studio is started first."
fi

echo "[INFO] Building and starting llm-gateway..."
sudo docker-compose up -d --build

echo "[INFO] Waiting for service to be ready..."
sleep 3

# 检查容器状态
if sudo docker ps --filter "name=hrbust-ai-llm-gateway" --filter "status=running" | grep -q hrbust-ai-llm-gateway; then
    echo "[INFO] llm-gateway is running"
    sudo docker-compose ps
else
    echo "[ERROR] llm-gateway failed to start"
    sudo docker-compose logs
    exit 1
fi
