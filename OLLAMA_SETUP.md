# Ollama 配置指南

## 🎯 概述

Ollama 不再包含在 Docker Compose 中，需要单独部署在宿主机或远程服务器上。

## 📋 部署选项

### 选项 1: 宿主机部署（推荐开发环境）

#### Windows
```powershell
# 1. 下载并安装 Ollama
# 访问 https://ollama.ai 下载 Windows 安装包

# 2. 启动 Ollama 服务
ollama serve

# 3. 下载模型
ollama pull llama2
# 或
ollama pull mistral
```

#### Linux
```bash
# 1. 安装 Ollama
curl -fsSL https://ollama.ai/install.sh | sh

# 2. 启动 Ollama 服务
ollama serve

# 3. 下载模型
ollama pull llama2
```

#### Mac
```bash
# 1. 使用 Homebrew 安装
brew install ollama

# 2. 启动服务
ollama serve

# 3. 下载模型
ollama pull llama2
```

### 选项 2: 远程服务器部署

```bash
# 在远程服务器上安装并启动 Ollama
# 确保防火墙开放 11434 端口

# 修改 .env 文件指向远程服务器
OLLAMA_URL=http://your-server-ip:11434
```

## ⚙️ 配置

### 1. 环境变量 (.env)

```env
# Ollama 地址
# Windows/Mac 使用 host.docker.internal
# Linux 使用宿主机 IP 或 host.docker.internal (需 Docker 20.10+)
OLLAMA_URL=http://host.docker.internal:11434

# 模型名称
OLLAMA_MODEL=llama2
```

### 2. 不同系统的配置

#### Windows
```env
OLLAMA_URL=http://host.docker.internal:11434
```

#### Mac
```env
OLLAMA_URL=http://host.docker.internal:11434
```

#### Linux
```env
# 方法 1: 使用宿主机 IP
OLLAMA_URL=http://192.168.1.100:11434

# 方法 2: 使用 host.docker.internal (Docker 20.10+)
OLLAMA_URL=http://host.docker.internal:11434
```

## 🚀 启动服务

### 1. 确保 Ollama 已运行

```bash
# 测试 Ollama 是否可访问
curl http://localhost:11434/api/tags
```

### 2. 启动 Docker 服务

```powershell
# Windows
.\docker-start.ps1

# Linux/Mac
bash docker-start.sh
```

## 🔍 故障排查

### 问题 1: Docker 无法连接 Ollama

**症状**: 服务启动但无法调用 LLM

**解决方案**:
```powershell
# Windows: 检查防火墙
# 确保 Ollama 允许外部访问
$env:OLLAMA_HOST="0.0.0.0"
ollama serve

# Linux: 检查端口监听
netstat -tlnp | grep 11434

# 修改 Ollama 监听地址
OLLAMA_HOST=0.0.0.0 ollama serve
```

### 问题 2: Linux 上 host.docker.internal 不可用

**解决方案**:
```env
# 使用宿主机 IP 地址
OLLAMA_URL=http://$(hostname -I | awk '{print $1}'):11434
```

或在 docker-compose.yml 中添加:
```yaml
extra_hosts:
  - "host.docker.internal:host-gateway"
```

### 问题 3: 模型未找到

```bash
# 列出已下载的模型
ollama list

# 下载新模型
ollama pull llama2
ollama pull mistral
ollama pull qwen
```

## 📊 常用命令

```bash
# 查看已安装模型
ollama list

# 下载模型
ollama pull <model>

# 删除模型
ollama rm <model>

# 运行模型（交互式）
ollama run <model>

# 查看模型信息
ollama show <model>
```

## 🔗 参考

- [Ollama 官方文档](https://ollama.ai/docs)
- [Ollama GitHub](https://github.com/ollama/ollama)
- [可用模型列表](https://ollama.ai/library)
