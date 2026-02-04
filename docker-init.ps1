# AifoxOS Docker 初始化脚本 (Windows PowerShell)
# 配置环境并检查服务状态

$ErrorActionPreference = "Stop"

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "AifoxOS Docker 初始化脚本" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

# 检查 Ollama 是否可访问
$OllamaUrl = $env:OLLAMA_URL
if (-not $OllamaUrl) {
    $OllamaUrl = "http://localhost:11434"
}

Write-Host "检查 Ollama 服务 ($OllamaUrl)..." -ForegroundColor Yellow

try {
    $response = Invoke-WebRequest -Uri "$OllamaUrl/api/tags" -UseBasicParsing -TimeoutSec 5
    if ($response.StatusCode -eq 200) {
        Write-Host "✓ Ollama 服务可访问" -ForegroundColor Green
        
        # 显示可用模型
        $models = $response.Content | ConvertFrom-Json
        if ($models.models) {
            Write-Host "可用模型:" -ForegroundColor Cyan
            foreach ($model in $models.models) {
                Write-Host "  - $($model.name)" -ForegroundColor White
            }
        }
    }
} catch {
    Write-Host "✗ 无法连接到 Ollama 服务" -ForegroundColor Red
    Write-Host "错误: $_" -ForegroundColor Gray
    Write-Host ""
    Write-Host "请确保:" -ForegroundColor Yellow
    Write-Host "1. Ollama 已安装在宿主机上" -ForegroundColor White
    Write-Host "2. Ollama 服务已启动 (ollama serve)" -ForegroundColor White
    Write-Host "3. 防火墙允许端口 11434" -ForegroundColor White
    Write-Host ""
    Write-Host "或修改 .env 文件中的 OLLAMA_URL 指向正确的地址" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "初始化完成！" -ForegroundColor Green
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "访问地址：" -ForegroundColor Yellow
Write-Host "  - AifoxOS:      http://localhost:8080/chat" -ForegroundColor White
Write-Host "  - 管理后台:     http://localhost:5173" -ForegroundColor White
Write-Host "  - FoxWorker:    http://localhost:8081" -ForegroundColor White
Write-Host "  - 健康检查:     http://localhost:8081/health" -ForegroundColor White
Write-Host ""

# 测试服务
try {
    $response = Invoke-WebRequest -Uri "http://localhost:8081/health" -UseBasicParsing -TimeoutSec 2
    if ($response.StatusCode -eq 200) {
        Write-Host "✓ FoxWorker 服务正常" -ForegroundColor Green
    }
} catch {
    Write-Host "✗ FoxWorker 服务尚未就绪" -ForegroundColor Yellow
}

try {
    $response = Invoke-WebRequest -Uri "http://localhost:8080" -UseBasicParsing -TimeoutSec 2
    if ($response.StatusCode -eq 200) {
        Write-Host "✓ AifoxOS 服务正常" -ForegroundColor Green
    }
} catch {
    Write-Host "✗ AifoxOS 服务尚未就绪" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "开始使用吧！" -ForegroundColor Cyan
Write-Host ""
