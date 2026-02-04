# AifoxOS 运行指南

## 📋 前置要求

在运行项目之前，请确保已安装以下软件：

| 软件 | 版本要求 | 用途 |
|------|---------|------|
| **Go** | 1.21+ | 后端开发语言 |
| **PostgreSQL** | 15+ | 数据库 |
| **Redis** | 7+ | 缓存和消息队列 |
| **Node.js** | 18+ | 前端管理后台 |
| **Ollama** | Latest | 本地大模型支持 |

---

## 🔧 安装步骤

### 1. 安装 Ollama 并拉取模型

**Windows:**
```powershell
# 下载并安装 Ollama
# 访问 https://ollama.ai 下载 Windows 安装包
# 或使用 winget
winget install Ollama.Ollama

# 拉取模型（推荐）
ollama pull llama2
# 或使用其他模型
ollama pull mistral
ollama pull qwen
```

**验证安装:**
```powershell
# 启动 Ollama 服务
ollama serve

# 在另一个终端测试
ollama run llama2 "Hello, how are you?"
```

### 2. 安装 PostgreSQL

**Windows:**
```powershell
# 使用 Chocolatey 安装
choco install postgresql

# 或从官网下载安装包
# https://www.postgresql.org/download/windows/

# 创建数据库
createdb -U postgres aifoxos
```

### 3. 安装 Redis

**Windows:**
```powershell
# 使用 Chocolatey 安装
choco install redis-64

# 启动 Redis 服务
redis-server

# 测试连接
redis-cli ping
# 应返回 PONG
```

### 4. 安装 Go 依赖

```powershell
cd d:/chenyu-project/aifox-os

# 安装基础依赖
go mod download

# 安装 CloudWeGo Eino 依赖
go get -u github.com/cloudwego/eino@v0.3.17
go get -u github.com/cloudwego/eino-ext/components/model/ollama@v0.3.17
go get -u github.com/cloudwego/eino-ext/components/model/openai@v0.3.17
go get -u github.com/cloudwego/eino-ext/components/model/qwen@v0.3.17
go mod tidy
```

### 5. 安装 Node.js 依赖

```powershell
cd d:/chenyu-project/aifox-os/foxworker-admin

# 安装依赖
npm install
```

---

## 🗄️ 数据库初始化

```powershell
# 执行数据库 Schema
cd d:/chenyu-project/aifox-os
psql -U postgres -d aifoxos -f configs/schema.sql

# 验证表是否创建成功
psql -U postgres -d aifoxos -c "\dt"
```

---

## ⚙️ 配置文件

根据您的环境修改配置文件：

### `configs/aifoxos.yaml`

```yaml
app:
  name: "aifoxos"
  port: 8080

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "你的密码"        # 修改这里
  database: "aifoxos"

redis:
  host: "localhost"
  port: 6379
  password: ""               # 如果 Redis 有密码，填在这里

llm:
  provider: "ollama"         # 使用本地模型
  ollama_url: "http://localhost:11434"
  model: "llama2"            # 修改为你的模型名称
  temperature: 0.7
  max_tokens: 2000
```

### `configs/foxworker.yaml`

```yaml
app:
  name: "foxworker"
  port: 8081

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "你的密码"        # 修改这里
  database: "aifoxos"

redis:
  host: "localhost"
  port: 6379

llm:
  provider: "ollama"
  ollama_url: "http://localhost:11434"
  model: "llama2"

worker:
  worker_id: "worker-1"
  heartbeat: 30
```

---

## 🚀 启动项目

需要打开 **3 个独立的终端窗口** 来分别运行各个服务。

### 终端 1: 启动 Ollama (如果还没启动)

```powershell
ollama serve
```

### 终端 2: 启动 Redis (如果还没启动)

```powershell
redis-server
```

### 终端 3: 启动 AifoxOS (聊天应用)

```powershell
cd d:/chenyu-project/aifox-os
go run cmd/aifoxos/main.go
```

**输出示例:**
```
2024/02/04 10:00:00 INFO AifoxOS starting on 0.0.0.0:8080
2024/02/04 10:00:00 INFO Database connected successfully
2024/02/04 10:00:00 INFO Redis connected successfully
2024/02/04 10:00:00 INFO LLM provider: ollama (model: llama2)
```

**访问地址:** http://localhost:8080/chat

### 终端 4: 启动 FoxWorker (Eino 版本)

```powershell
cd d:/chenyu-project/aifox-os
go run cmd/foxworker-eino/main.go
```

**输出示例:**
```
2024/02/04 10:01:00 INFO EinoFoxWorker starting...
2024/02/04 10:01:00 INFO Worker ID: worker-1
2024/02/04 10:01:00 INFO LLM provider: ollama
2024/02/04 10:01:00 INFO Loaded 9 tools
2024/02/04 10:01:00 INFO EinoFoxWorker admin server starting on 0.0.0.0:8081
```

### 终端 5: 启动 FoxWorker Admin (管理后台)

```powershell
cd d:/chenyu-project/aifox-os/foxworker-admin
npm run dev
```

**输出示例:**
```
VITE v5.x.x  ready in xxx ms

  ➜  Local:   http://localhost:5173/
  ➜  Network: use --host to expose
```

---

## 🌐 访问地址

| 服务 | URL | 说明 |
|------|-----|------|
| **AifoxOS 聊天界面** | http://localhost:8080/chat | 用户聊天交互 |
| **AifoxOS 首页** | http://localhost:8080/ | 主页 |
| **FoxWorker Admin** | http://localhost:5173 | 管理后台 |
| **AifoxOS API** | http://localhost:8080/api | RESTful API |
| **FoxWorker API** | http://localhost:8081/api | Worker API |
| **健康检查** | http://localhost:8081/health | 服务健康状态 |

---

## 🧪 测试

### 1. 测试 AifoxOS

浏览器访问 http://localhost:8080/chat，输入消息：
```
帮我写一个Python爬虫脚本
```

### 2. 测试 FoxWorker API

```powershell
# 健康检查
curl http://localhost:8081/health

# 查看 Worker 信息
curl http://localhost:8081/api/worker/info

# 查看可用工具
curl http://localhost:8081/api/tools

# 执行查询
curl -X POST http://localhost:8081/api/execute `
  -H "Content-Type: application/json" `
  -d '{"query": "帮我写一个快速排序算法"}'
```

### 3. 测试 WebSocket

浏览器控制台执行：
```javascript
const ws = new WebSocket('ws://localhost:8080/api/ws');
ws.onmessage = (event) => console.log(event.data);
ws.send(JSON.stringify({ type: 'message', content: 'Hello' }));
```

---

## 📦 使用 Makefile (可选)

项目提供了 Makefile 来简化构建和运行：

```powershell
# 构建所有服务
make build

# 运行 AifoxOS
make run-aifoxos

# 运行 FoxWorker
make run-foxworker

# 初始化数据库
make init-db

# 运行测试
make test

# 代码格式化
make fmt

# 代码检查
make lint
```

---

## 🔍 故障排查

### 问题 1: 无法连接到数据库

**错误信息:** `failed to connect to database: connection refused`

**解决方案:**
```powershell
# 检查 PostgreSQL 服务是否运行
sc query postgresql-x64-15

# 启动服务
net start postgresql-x64-15

# 测试连接
psql -U postgres -h localhost -c "SELECT version();"
```

### 问题 2: 无法连接到 Redis

**错误信息:** `failed to connect to redis: dial tcp: connectex: No connection could be made`

**解决方案:**
```powershell
# 检查 Redis 是否运行
redis-cli ping

# 如果没有响应，启动 Redis
redis-server
```

### 问题 3: Ollama 无法访问

**错误信息:** `failed to connect to ollama: dial tcp: connectex: No connection could be made`

**解决方案:**
```powershell
# 启动 Ollama 服务
ollama serve

# 测试连接
curl http://localhost:11434/api/tags

# 检查模型是否存在
ollama list
```

### 问题 4: 端口被占用

**错误信息:** `bind: address already in use`

**解决方案:**
```powershell
# 查看端口占用
netstat -ano | findstr :8080
netstat -ano | findstr :8081

# 终止进程 (替换 PID)
taskkill /PID <PID> /F

# 或修改配置文件中的端口
```

### 问题 5: Go 依赖下载失败

**错误信息:** `module not found` 或 `connect: connection refused`

**解决方案:**
```powershell
# 设置 Go 代理 (如果在国内)
$env:GOPROXY="https://goproxy.cn,direct"

# 清理缓存后重试
go clean -modcache
go mod download
```

---

## 📊 监控和日志

### 查看日志

所有服务都会输出日志到终端，日志级别在配置文件中设置：
- `debug` - 详细调试信息
- `info` - 一般信息
- `warn` - 警告信息
- `error` - 错误信息

### 数据库查询

```powershell
# 连接数据库
psql -U postgres -d aifoxos

# 查看活跃会话
SELECT * FROM sessions ORDER BY created_at DESC LIMIT 10;

# 查看任务状态
SELECT * FROM tasks ORDER BY created_at DESC LIMIT 10;

# 查看 Worker 状态
SELECT * FROM workers WHERE status = 'active';
```

### Redis 查询

```powershell
# 连接 Redis
redis-cli

# 查看任务队列
LRANGE task_queue 0 10

# 查看在线 Workers
HGETALL workers

# 查看缓存键
KEYS task:*
```

---

## 🚦 生产环境部署

### 1. 修改配置

将 `configs/*.yaml` 中的 `debug` 设置为 `false`：
```yaml
app:
  debug: false
```

### 2. 使用环境变量

```powershell
$env:DB_PASSWORD="strong_password"
$env:REDIS_PASSWORD="redis_password"
$env:LLM_API_KEY="your_api_key"
```

### 3. 构建可执行文件

```powershell
make build

# 输出文件在 bin/ 目录:
# - aifoxos.exe
# - foxworker.exe
```

### 4. 使用进程管理器

推荐使用 Supervisor 或 systemd 来管理服务进程。

---

## 📚 更多信息

- **主 README:** README.md
- **Eino 集成文档:** README-EINO.md
- **CloudWeGo Eino:** https://www.cloudwego.io/zh/docs/eino/
- **Ollama 文档:** https://ollama.ai/docs/
- **Hertz 文档:** https://www.cloudwego.io/zh/docs/hertz/

---

## 💡 提示

1. **首次运行**建议先确保 Ollama 能正常响应
2. 可以先单独测试 Worker API，确保 LLM 调用正常
3. 查看 FoxWorker Admin 监控任务执行状态
4. 使用浏览器开发者工具查看 WebSocket 消息流

---

**祝你使用愉快！** 🎉
