# AifoxOS 快速开始指南

## 🐳 Docker 部署（推荐，2分钟启动）

### Windows 用户

```powershell
# 1. 确保 Docker Desktop 已启动

# 2. 一键启动所有服务
.\docker-start.ps1

# 3. 下载 Ollama 模型（首次使用）
.\docker-init.ps1 llama2

# 4. 开始使用！
# 聊天界面: http://localhost:8080/chat
# 管理后台: http://localhost:5173
```

### Linux/Mac 用户

```bash
# 1. 一键启动所有服务
docker-compose up -d

# 2. 下载 Ollama 模型（首次使用）
bash docker-init.sh llama2

# 3. 开始使用！
# 聊天界面: http://localhost:8080/chat
# 管理后台: http://localhost:5173
```

---

## 💻 本地开发环境

如果需要进行开发，请参考 [RUN_GUIDE.md](RUN_GUIDE.md) 获取详细说明。

### 快速启动（3个终端）

**终端 1 - Ollama:**
```powershell
ollama serve
```

**终端 2 - Redis:**
```powershell
redis-server
```

**终端 3 - AifoxOS:**
```powershell
cd d:/chenyu-project/aifox-os
go run cmd/aifoxos/main.go
```

**终端 4 - FoxWorker:**
```powershell
cd d:/chenyu-project/aifox-os
go run cmd/foxworker-eino/main.go
```

**终端 5 - Admin:**
```powershell
cd d:/chenyu-project/aifox-os/foxworker-admin
npm run dev
```

---

## 📝 常用命令

### Docker 命令

```powershell
# 启动服务
.\docker-start.ps1

# 停止服务（保留数据）
.\docker-stop.ps1

# 查看日志
.\docker-logs.ps1
.\docker-logs.ps1 aifoxos    # 查看特定服务

# 使用 Makefile
make docker-up               # 启动
make docker-down             # 停止
make docker-logs             # 查看日志
make docker-clean            # 清理
```

### 本地开发命令

```powershell
# 构建
make build

# 运行
make run-aifoxos
make run-foxworker

# 初始化数据库
make init-db
```

---

## 🔍 测试服务

```powershell
# 测试 AifoxOS
curl http://localhost:8080

# 测试 FoxWorker
curl http://localhost:8081/health

# 测试 Worker API
curl http://localhost:8081/api/tools
```

---

## ⚙️ 常见问题

### 1. Docker 容器启动失败

```powershell
# 查看日志
docker-compose logs

# 重启服务
docker-compose restart

# 完全清理重新开始
.\docker-stop.ps1  # 选择删除数据卷
docker system prune -f
.\docker-start.ps1
```

### 2. Ollama 模型下载慢

可以手动指定其他模型：
```powershell
# 使用 mistral
.\docker-init.ps1 mistral

# 使用 qwen
.\docker-init.ps1 qwen

# 查看可用模型
docker exec -it aifoxos-ollama ollama list
```

### 3. 端口被占用

修改 `docker-compose.yml` 中的端口映射：
```yaml
ports:
  - "8081:8080"  # 改为 "8081:8080" -> "9080:8080"
```

---

## 📚 更多文档

- **DOCKER.md** - Docker 完整部署指南
- **RUN_GUIDE.md** - 本地开发完整指南
- **README.md** - 项目概述和架构
- **README-EINO.md** - CloudWeGo Eino 集成说明

---

## 🎉 开始使用

访问聊天界面 http://localhost:8080/chat，开始与 AI 对话！

示例对话：
- "帮我写一个 Python 爬虫"
- "分析这段代码的性能问题"
- "搜索最新的 AI 技术趋势"
- "生成一个快速排序算法"
