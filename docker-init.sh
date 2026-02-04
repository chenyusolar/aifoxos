#!/bin/bash

# AifoxOS Docker 初始化脚本
# 用于首次启动时拉取 Ollama 模型

set -e

echo "==================================="
echo "AifoxOS Docker 初始化脚本"
echo "==================================="

# 等待 Ollama 服务启动
echo "等待 Ollama 服务启动..."
until curl -s http://localhost:11434/api/tags > /dev/null 2>&1; do
    echo "  Ollama 未就绪，等待中..."
    sleep 2
done

echo "Ollama 服务已就绪！"

# 检查模型是否已下载
MODEL_NAME=${1:-llama2}

echo ""
echo "检查模型: $MODEL_NAME"

if docker exec aifoxos-ollama ollama list | grep -q "$MODEL_NAME"; then
    echo "模型 $MODEL_NAME 已存在，跳过下载"
else
    echo "正在下载模型 $MODEL_NAME..."
    docker exec aifoxos-ollama ollama pull "$MODEL_NAME"
    echo "模型 $MODEL_NAME 下载完成！"
fi

echo ""
echo "==================================="
echo "初始化完成！"
echo "==================================="
echo ""
echo "访问地址："
echo "  - AifoxOS:      http://localhost:8080/chat"
echo "  - 管理后台:     http://localhost:5173"
echo "  - FoxWorker:    http://localhost:8081"
echo ""
