# AifoxOS Docker 日志查看脚本 (Windows PowerShell)

$ErrorActionPreference = "Stop"

param(
    [string]$Service = ""
)

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "AifoxOS Docker 日志" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

if ([string]::IsNullOrEmpty($Service)) {
    Write-Host "显示所有服务日志（按 Ctrl+C 退出）..." -ForegroundColor Yellow
    docker-compose logs -f
} else {
    Write-Host "显示 $Service 服务日志（按 Ctrl+C 退出）..." -ForegroundColor Yellow
    docker-compose logs -f $Service
}
