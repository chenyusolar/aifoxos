# AifoxOS with CloudWeGo Eino

本项目已升级为使用 **CloudWeGo Eino** 框架来实现所有 LLM 和 Agent 功能。

## 🎯 Eino 框架集成

### 核心特性

1. **统一 LLM 接口** - 支持多个 Provider:
   - ✅ **Ollama** (本地大模型)
   - ✅ **OpenAI** (GPT-3.5/GPT-4)
   - ✅ **Qwen** (通义千问)

2. **Agent Development Kit (ADK)**
   - ✅ ChatModelAgent - ReAct 模式智能体
   - ✅ 自动工具调用
   - ✅ 多轮对话状态管理
   - ✅ 流式输出支持

3. **Tools 系统**
   - ✅ 标准化 Tool 接口
   - ✅ JSON Schema 参数验证
   - ✅ 可扩展工具注册
   - ✅ 10+ 内置 Skills

## 📁 新增目录结构

```
internal/
└── shared/
    └── eino/               # Eino 框架集成
        ├── llm.go          # LLM 客户端封装
        ├── agent.go        # Agent 封装
        ├── tools.go        # Tools 封装
        └── agents.go       # 预置 Agents

internal/foxworker/
└── eino_worker/           # Eino Worker
    ├── eino_worker.go     # Eino Worker 实现
    ├── skills.go           # Eino Tools 构建
    └── manager.go         # Eino Manager

cmd/
└── foxworker-eino/        # Eino Worker 可执行程序
    └── main.go
```

## 🚀 使用 Eino 版本

### 1. 安装 Eino 依赖

```bash
go get -u github.com/cloudwego/eino@v0.3.17
go get -u github.com/cloudwego/eino-ext/components/model/qwen@v0.3.17
go get -u github.com/cloudwego/eino-ext/components/model/ollama@v0.3.17
go get -u github.com/cloudwego/eino-ext/components/model/openai@v0.3.17
```

### 2. 运行 Eino Worker

```bash
cd cmd/foxworker-eino
go run main.go
```

### 3. 测试 API

```bash
# 查看健康状态
curl http://localhost:8081/health

# 查看可用工具
curl http://localhost:8081/api/tools

# 执行查询
curl -X POST http://localhost:8081/api/execute \
  -H "Content-Type: application/json" \
  -d '{"query": "帮我写一个Python爬虫"}'
```
