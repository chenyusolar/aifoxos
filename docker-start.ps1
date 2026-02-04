# AifoxOS Docker 快速启动脚本 (Windows PowerShell)
# 一键启动所有 Docker 容器

$ErrorActionPreference = "Stop"

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "AifoxOS Docker 启动脚本" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

# 检查 Docker 是否运行
try {
    $dockerVersion = docker version --format "{{.Server.Version}}" 2>&1
    if ($LASTEXITCODE -ne 0) {
        throw "Docker 未运行"
    }
    Write-Host "✓ Docker 版本: $dockerVersion" -ForegroundColor Green
} catch {
    Write-Host "✗ 错误: Docker 未运行或未安装！" -ForegroundColor Red
    Write-Host "请先启动 Docker Desktop" -ForegroundColor Yellow
    exit 1
}

Write-Host ""

# 检查 docker-compose.yml 是否存在
if (-not (Test-Path "docker-compose.yml")) {
    Write-Host "✗ 错误: 找不到 docker-compose.yml 文件！" -ForegroundColor Red
    exit 1
}

# 检查 .env 文件是否存在
if (-not (Test-Path ".env")) {
    Write-Host "创建默认 .env 文件..." -ForegroundColor Yellow
    @"
OLLAMA_URL=http://host.docker.internal:11434
OLLAMA_MODEL=llama2
"@ | Out-File -FilePath ".env" -Encoding UTF8
}

# 加载环境变量
Get-Content .env | ForEach-Object {
    if ($_ -match '^([^#][^=]*)=(.*)$') {
        [Environment]::SetEnvironmentVariable($matches[1], $matches[2], "Process")
    }
}

# 检查 Ollama 是否可访问
Write-Host "检查 Ollama 服务..." -ForegroundColor Yellow
$ollamaUrl = $env:OLLAMA_URL
if (-not $ollamaUrl) {
    $ollamaUrl = "http://localhost:11434"
}

try {
    $response = Invoke-WebRequest -Uri "$ollamaUrl/api/tags" -UseBasicParsing -TimeoutSec 3
    if ($response.StatusCode -eq 200) {
        Write-Host "✓ Ollama 服务可访问 ($ollamaUrl)" -ForegroundColor Green
    }
} catch {
    Write-Host "⚠ 警告: 无法连接到 Ollama ($ollamaUrl)" -ForegroundColor Yellow
    Write-Host "  请确保 Ollama 已在宿主机上运行" -ForegroundColor Gray
    Write-Host "  或修改 .env 文件中的 OLLAMA_URL" -ForegroundColor Gray
}

Write-Host ""

# 构建镜像（如果需要）
Write-Host "检查 Docker 镜像..." -ForegroundColor Yellow
$needBuild = $false

try {
    $images = docker images --format "{{.Repository}}"
    if ($images -notcontains "aifoxos-aifoxos") {
        $needBuild = $true
    }
} catch {
    $needBuild = $true
}

if ($needBuild) {
    Write-Host "构建 Docker 镜像..." -ForegroundColor Yellow
    docker-compose build
    if ($LASTEXITCODE -ne 0) {
        Write-Host "✗ 错误: Docker 镜像构建失败！" -ForegroundColor Red
        exit 1
    }
    Write-Host "✓ Docker 镜像构建完成" -ForegroundColor Green
} else {
    Write-Host "✓ Docker 镜像已存在" -ForegroundColor Green
}

Write-Host ""

# 启动容器
Write-Host "启动 Docker 容器..." -ForegroundColor Yellow
docker-compose up -d

if ($LASTEXITCODE -ne 0) {
    Write-Host "✗ 错误: Docker 容器启动失败！" -ForegroundColor Red
    exit 1
}

Write-Host "✓ Docker 容器启动成功" -ForegroundColor Green
Write-Host ""

# 等待服务启动
Write-Host "等待服务启动..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# 显示容器状态
Write-Host ""
Write-Host "容器状态：" -ForegroundColor Cyan
docker-compose ps

Write-Host ""
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "服务已启动！" -ForegroundColor Green
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "访问地址：" -ForegroundColor Yellow
Write-Host "  - AifoxOS:      http://localhost:8080/chat" -ForegroundColor White
Write-Host "  - 管理后台:     http://localhost:5173" -ForegroundColor White
Write-Host "  - FoxWorker:    http://localhost:8081" -ForegroundColor White
Write-Host ""
Write-Host "环境变量配置 (.env):" -ForegroundColor Yellow
Write-Host "  OLLAMA_URL=$ollamaUrl" -ForegroundColor Gray
Write-Host ""
Write-Host "查看日志: docker-compose logs -f" -ForegroundColor Gray
Write-Host "停止服务: docker-compose down" -ForegroundColor Gray
Write-Host ""
