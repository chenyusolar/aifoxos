# AifoxOS Docker 停止脚本 (Windows PowerShell)

$ErrorActionPreference = "Stop"

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "AifoxOS Docker 停止脚本" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

# 询问是否删除数据卷
$removeVolumes = Read-Host "是否删除数据卷？(y/N，默认: N)"

if ($removeVolumes -eq 'y' -or $removeVolumes -eq 'Y') {
    Write-Host "停止并删除 Docker 容器和数据卷..." -ForegroundColor Yellow
    docker-compose down -v
    Write-Host "✓ 容器和数据卷已删除" -ForegroundColor Green
} else {
    Write-Host "停止 Docker 容器..." -ForegroundColor Yellow
    docker-compose down
    Write-Host "✓ 容器已停止（数据已保留）" -ForegroundColor Green
}

Write-Host ""
Write-Host "服务已停止" -ForegroundColor Cyan
Write-Host ""
