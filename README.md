# AifoxOS + FoxWorker

AI-powered distributed agent system with local LLM support.

## 🏗️ Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  AifoxOS    │────▶│  Redis      │◀────│  FoxWorker  │
│  (Hertz)    │     │  Queue      │     │  (Agents)   │
└─────────────┘     └─────────────┘     └─────────────┘
       │                                       │
       ▼                                       ▼
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│  Web UI     │     │ PostgreSQL  │     │  Ollama     │
│  (HTML/WS)  │     │  Database   │     │  (LLM)      │
└─────────────┘     └─────────────┘     └─────────────┘
                                                    │
                                                    ▼
                                           ┌─────────────┐
                                           │ FoxWorker   │
                                           │ Admin UI    │
                                           │ (Vue3+TS)   │
                                           └─────────────┘
```

## 📁 Project Structure

```
aifox-os/
├── cmd/
│   ├── aifoxos/          # Main chat application
│   ├── foxworker/        # Worker agent service
│   └── foxworker-eino/   # Eino-based worker
├── internal/
│   ├── aifoxos/          # AifoxOS implementation
│   ├── foxworker/        # FoxWorker implementation
│   │   ├── agent/        # Agents (semantic, planning, executor)
│   │   ├── skills/       # Skills registry & implementations
│   │   ├── worker/       # Worker manager
│   │   └── eino_worker/  # Eino worker implementation
│   └── shared/           # Shared components
│       ├── llm/          # LLM clients (Ollama, OpenAI)
│       ├── eino/         # CloudWeGo Eino integration
│       ├── db/           # Database utilities
│       ├── config/       # Configuration
│       └── types/        # Common types
├── web/
│   └── templates/        # HTML templates
├── foxworker-admin/      # Vue3 admin dashboard
├── docker/               # Docker configurations
├── configs/              # Configuration files
├── docker-compose.yml    # Docker Compose配置
├── docker-*.ps1          # Windows PowerShell scripts
├── docker-*.sh           # Linux/Mac shell scripts
├── Makefile              # Build commands
├── DOCKER.md             # Docker deployment guide
└── RUN_GUIDE.md          # Local development guide
```

## 🚀 Quick Start

### Docker 部署 (推荐)

最简单的方式是使用 Docker Compose 一键启动所有服务。

```powershell
# Windows PowerShell
# 1. 启动所有服务
.\docker-start.ps1

# 2. 下载 Ollama 模型
.\docker-init.ps1 llama2

# 3. 访问服务
# AifoxOS: http://localhost:8080/chat
# Admin: http://localhost:5173
```

```bash
# Linux/Mac
# 1. 启动所有服务
docker-compose up -d

# 2. 下载 Ollama 模型
bash docker-init.sh llama2

# 3. 访问服务
# AifoxOS: http://localhost:8080/chat
# Admin: http://localhost:5173
```

**详细的 Docker 部署说明请查看 [DOCKER.md](DOCKER.md)**

---

### 本地开发

如果您需要本地开发环境，请按照以下步骤操作。

#### Prerequisites

- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Node.js 18+
- Ollama (for local LLM)

### 1. Install Ollama and pull a model

```bash
# Install Ollama from https://ollama.ai
# Pull a model
ollama pull llama2
# or
ollama pull mistral
```

### 2. Setup Database

```bash
# Create PostgreSQL database
createdb aifoxos

# Run schema
psql -U postgres -d aifoxos -f configs/schema.sql
```

### 3. Configure

Edit `configs/aifoxos.yaml` and `configs/foxworker.yaml`:

```yaml
database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "your_password"
  database: "aifoxos"

llm:
  provider: "ollama"  # or "openai"
  ollama_url: "http://localhost:11434"
  model: "llama2"  # or "mistral"
```

### 4. Run AifoxOS

```bash
# Install dependencies
go mod download

# Run
make run-aifoxos
```

Visit http://localhost:8080

### 5. Run FoxWorker

```bash
# In another terminal
make run-foxworker
```

### 6. Run FoxWorker Admin

```bash
cd foxworker-admin
npm install
npm run dev
```

Visit http://localhost:5173

## 🤖 Agent Architecture

### Semantic Agent
- Analyzes user queries
- Extracts intent, entities, and parameters
- Determines task type

### Planning Agent
- Creates execution plans
- Breaks down tasks into steps
- Selects appropriate skills

### Executor Agent
- Executes plans using skills
- Orchestrates multi-step tasks
- Handles errors and retries

## 🛠️ Skills System

Built-in skills:
- `code_generate` - Generate code from descriptions
- `code_analyze` - Analyze code structure
- `web_search` - Search the web
- `web_scrape` - Scrape web pages
- `file_read` - Read files
- `file_write` - Write files
- `data_query` - Query databases
- `data_analyze` - Analyze data
- `text_completion` - LLM text completion
- `image_generation` - Generate images

### Adding Custom Skills

```go
type MySkill struct{}

func (s *MySkill) Execute(ctx context.Context, input map[string]interface{}) (interface{}, error) {
    // Your implementation
    return result, nil
}

func (s *MySkill) Name() string {
    return "my_skill"
}

func (s *MySkill) Description() string {
    return "My custom skill description"
}

// Register
registry.RegisterSkill(&MySkill{})
```

## 📊 API Endpoints

### AifoxOS API
- `POST /api/chat/message` - Send a message
- `GET /api/chat/sessions` - List sessions
- `POST /api/chat/sessions` - Create session
- `GET /api/tasks` - List tasks
- `WS /api/ws` - WebSocket connection

### FoxWorker API
- `GET /health` - Health check
- `GET /api/worker/info` - Worker info
- `GET /api/worker/capabilities` - Available capabilities
- `GET /api/skills` - List skills
- `POST /api/skills` - Create skill
- `DELETE /api/skills/:id` - Delete skill
- `GET /api/tasks` - List worker tasks

## 🧪 Testing

```bash
# Run tests
go test ./...

# Run with coverage
go test -cover ./...
```

## 🔧 Configuration

### Environment Variables

```bash
# Override config file settings
export APP_PORT=8080
export DB_HOST=localhost
export DB_PASSWORD=your_password
export LLM_API_KEY=your_openai_key
```

## 📝 Database Schema

See `configs/schema.sql` for the complete database schema including:
- Users, Sessions, Messages
- Tasks, Worker stats
- Skills, Skill executions
- Tools, Agent plans
- LLM usage logs

## 🎯 Features

- ✅ Local LLM support via Ollama
- ✅ Multi-provider LLM (OpenAI, Claude, etc.)
- ✅ Distributed worker architecture
- ✅ Skill-based task execution
- ✅ Multi-agent collaboration
- ✅ Real-time WebSocket communication
- ✅ Task queue with Redis
- ✅ PostgreSQL persistence
- ✅ Vue3 admin dashboard
- ✅ RESTful API

## 🤝 Contributing

1. Fork the project
2. Create your feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## 📄 License

MIT License

## 🙏 Acknowledgments

- CloudWeGo Hertz Framework
- Ollama for local LLM
- Vue.js and Element Plus
