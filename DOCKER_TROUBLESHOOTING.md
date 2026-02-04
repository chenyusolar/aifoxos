# Docker 故障排查指南

## 问题 1: 数据库连接失败

### 错误信息
```
failed to connect to `user=postgres database=aifoxos`:
127.0.0.1:5432 (localhost): dial error: connection refused
```

### 原因
Docker 容器内的 `localhost` 指的是容器本身，不是宿主机或其他容器。

### 解决方案

#### 方法 1: 使用 Docker 专用配置（已修复）
已创建 `configs/aifoxos.docker.yaml` 和 `configs/foxworker.docker.yaml`，其中：
- 数据库主机使用 `postgres`（Docker 服务名）
- Redis 主机使用 `redis`（Docker 服务名）

#### 方法 2: 重新构建镜像
```powershell
# 停止并删除旧容器
docker-compose down

# 重新构建并启动
docker-compose up -d --build

# 查看日志
docker-compose logs -f aifoxos
```

## 问题 2: 服务启动顺序问题

### 症状
应用启动时数据库还未就绪，导致连接失败。

### 解决方案
已在 docker-compose.yml 中添加 `depends_on` 和 `healthcheck`：
```yaml
depends_on:
  postgres:
    condition: service_healthy
  redis:
    condition: service_healthy
```

## 问题 3: 无法连接到 Ollama

### 错误信息
```
connection refused to ollama
```

### 解决方案

#### Windows/Mac
```env
OLLAMA_URL=http://host.docker.internal:11434
```

#### Linux
```env
# 使用宿主机 IP
OLLAMA_URL=http://192.168.1.100:11434
```

确保 Ollama 允许外部访问：
```bash
OLLAMA_HOST=0.0.0.0 ollama serve
```

## 常用调试命令

```powershell
# 查看容器状态
docker-compose ps

# 查看服务日志
docker-compose logs -f aifoxos
docker-compose logs -f foxworker
docker-compose logs -f postgres

# 进入容器内部
docker exec -it aifoxos-app sh
docker exec -it aifoxos-postgres psql -U postgres -d aifoxos

# 测试网络连接
docker exec -it aifoxos-app ping postgres
docker exec -it aifoxos-app ping redis

# 重启单个服务
docker-compose restart aifoxos
docker-compose restart foxworker
```

## 完全重置

```powershell
# 停止并删除所有容器、网络、卷
docker-compose down -v

# 删除镜像
docker rmi aifoxos-aifoxos aifoxos-foxworker

# 重新构建
docker-compose up -d --build
```
