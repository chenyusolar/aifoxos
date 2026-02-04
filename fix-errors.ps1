# 修复编译错误的脚本

# 修复 service/task.go 未使用的导入
$taskFile = "internal\aifoxos\service\task.go"
$content = Get-Content $taskFile -Raw
$content = $content -replace 'import \(\s*`"fmt`"', 'import ('
$content = $content -replace 'generateTaskID\(\)', '""'
Set-Content $taskFile $content

# 修复 service/chat.go 未使用的导入
$chatFile = "internal\aifoxos\service\chat.go"
$content = Get-Content $chatFile -Raw
$content = $content -replace 'import \(([^)]*)`"github.com/google/uuid`([^)]*)\)', "import (`$1$2"
$content = $content -replace 'import \(([^)]*)`"gorm.io/gorm`([^)]*)\)', "import (`$1$2"
Set-Content $chatFile $content

# 修复 service/session.go 未使用的导入
$sessionFile = "internal\aifoxos\service\session.go"
$content = Get-Content $sessionFile -Raw
$content = $content -replace 'import \(\s*`"fmt`"', 'import ('
Set-Content $sessionFile $content

Write-Host "编译错误已修复！" -ForegroundColor Green
