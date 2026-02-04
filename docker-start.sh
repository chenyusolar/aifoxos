#!/bin/bash

# AifoxOS Docker 快速启动脚本 (Linux/Mac)
# 一键启动所有 Docker 容器

set -e

echo "====================================="
echo "AifoxOS Docker 启动脚本"
echo "====================================="
echo ""

# 检查 Docker 是否运行
if ! docker version &> /dev/null; then
    echo "✗ 错误: Docker 未运行或未安装！"
    echo "请先启动 Docker"
    exit 1
fi

echo "✓ Docker 运行正常"
echo ""

# 检查 docker-compose.yml 是否存在
if [ ! -f "docker-compose.yml" ]; then
    echo "✗ 错误: 找不到 docker-compose.yml 文件！"
    exit 1
fi

# 检查 .env 文件是否存在
if [ ! -f ".env" ]; then
    echo "创建默认 .env 文件..."
    cat > .env << 'EOF'
OLLAMA_URL=http://host.docker.internal:11434
OLLAMA_MODEL=llama2
EOF
fi

# 加载环境变量
export $(grep -v '^#' .env | xargs)

# 检查 Ollama 是否可访问
echo "检查 Ollama 服务..."
OLLAMA_URL=${OLLAMA_URL:-http://localhost:11434}

if curl -s "$OLLAMA_URL/api/tags" > /dev/null 2>&1; then
    echo "✓ Ollama 服务可访问 ($OLLAMA_URL)"
else
    echo "⚠ 警告: 无法连接到 Ollama ($OLLAMA_URL)"
    echo "  请确保 Ollama 已在宿主机上运行"
    echo "  或修改 .env 文件中的 OLLAMA_URL"
fi

echo ""

# 构建并启动容器
echo "构建并启动 Docker 容器..."
docker-compose up -d --build

echo ""
echo "====================================="
echo "服务已启动！"
echo "====================================="
echo ""
echo "访问地址："
echo "  - AifoxOS:      http://localhost:8080/chat"
echo "  - 管理后台:     http://localhost:5173"
echo "  - FoxWorker:    http://localhost:8081"
echo ""
echo "查看日志: docker-compose logs -f"
echo "停止服务: docker-compose down"
echo ""
