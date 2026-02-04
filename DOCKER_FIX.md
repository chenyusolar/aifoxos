# Docker 构建修复

## 问题
Eino 框架需要 Go 1.23+，但 Docker 基础镜像使用 Go 1.21。

## 解决方案
在 Dockerfile 中设置 `GOTOOLCHAIN=auto`，让 Go 自动下载所需版本的工具链。

## 修改内容

### Dockerfile.aifoxos
```dockerfile
# 设置 Go 工具链自动下载
ENV GOTOOLCHAIN=auto
```

### Dockerfile.foxworker
```dockerfile
# 设置 Go 工具链自动下载
ENV GOTOOLCHAIN=auto
```

## 重新构建

```powershell
docker-compose down
docker-compose up -d --build
```

## 验证

```powershell
# 查看容器状态
docker-compose ps

# 查看日志
docker-compose logs -f aifoxos
docker-compose logs -f foxworker
```
