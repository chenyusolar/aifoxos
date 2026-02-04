# AifoxOS Docker 部署指南

## 🐳 使用 Docker 部署

### 前置要求

- Docker 20.10+
- Docker Compose 2.0+

### 快速启动

```bash
# 克隆项目
cd d:/chenyu-project/aifox-os

# 一键启动所有服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 等待服务启动完成，然后拉取 Ollama 模型
# 拉取 llama2 模型
bash docker-init.sh llama2
# 或拉取其他模型
bash docker-init.sh mistral
```

### 服务说明

| 服务 | 端口 | 说明 |
|------|------|------|
| postgres | 5432 | PostgreSQL 数据库 |
| redis | 6379 | Redis 缓存 |
| ollama | 11434 | 本地 LLM 服务 |
| aifoxos | 8080 | 聊天应用 |
| foxworker | 8081 | Worker 服务 |
| foxworker-admin | 5173 | 管理后台 |

### 常用命令

```bash
# 启动所有服务
docker-compose up -d

# 停止所有服务
docker-compose down

# 停止并删除数据卷
docker-compose down -v

# 重启单个服务
docker-compose restart aifoxos
docker-compose restart foxworker

# 查看服务状态
docker-compose ps

# 查看日志
docker-compose logs -f aifoxos
docker-compose logs -f foxworker

# 进入容器
docker exec -it aifoxos-app sh
docker exec -it aifoxos-postgres psql -U postgres -d aifoxos
```

### 拉取 Ollama 模型

首次启动需要拉取模型：

```bash
# 拉取默认模型 (llama2)
bash docker-init.sh

# 拉取指定模型
bash docker-init.sh mistral
bash docker-init.sh qwen
```

或直接执行：

```bash
# 进入 Ollama 容器拉取模型
docker exec -it aifoxos-ollama sh
ollama pull llama2
ollama pull mistral
exit
```

### 修改配置

编辑 `docker-compose.yml` 中的环境变量：

```yaml
environment:
  - LLM_MODEL=mistral  # 修改为你想要的模型
  - DB_PASSWORD=your_password  # 修改数据库密码
```

然后重启服务：

```bash
docker-compose down
docker-compose up -d
```

### 数据持久化

数据存储在 Docker 卷中：

```bash
# 查看卷
docker volume ls | grep aifoxos

# 备份数据
docker run --rm -v aifoxos_postgres_data:/data -v $(pwd):/backup alpine tar czf /backup/postgres-backup.tar.gz -C /data .

# 恢复数据
docker run --rm -v aifoxos_postgres_data:/data -v $(pwd):/backup alpine tar xzf /backup/postgres-backup.tar.gz -C /data
```

### 健康检查

```bash
# 检查所有服务健康状态
docker-compose ps

# 检查 AifoxOS
curl http://localhost:8080/health

# 检查 FoxWorker
curl http://localhost:8081/health
```

### 生产环境部署

1. 修改 `docker-compose.yml`：
   - 修改默认密码
   - 使用 `networks` 暴露到指定网络
   - 配置资源限制

2. 使用 Nginx 反向代理：

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:8080;
    }

    location /admin/ {
        proxy_pass http://localhost:5173/;
    }
}
```

3. 配置 SSL（推荐使用 Let's Encrypt）

### 故障排查

```bash
# 查看服务日志
docker-compose logs aifoxos
docker-compose logs foxworker

# 检查网络连接
docker-compose exec aifoxos ping postgres

# 检查数据库
docker-compose exec postgres psql -U postgres -d aifoxos -c "SELECT * FROM workers;"

# 重启服务
docker-compose restart aifoxos
```

### 性能优化

1. **Ollama 性能**：确保 Docker 有足够的 CPU 和内存
2. **Redis 缓存**：配置最大内存限制
3. **PostgreSQL**：调整连接池大小
4. **日志级别**：生产环境设置为 `warn` 或 `error`

### 卸载

```bash
# 停止并删除所有容器、网络、卷
docker-compose down -v

# 删除 Docker 镜像
docker rmi aifoxos-aifoxos aifoxos-foxworker
```
