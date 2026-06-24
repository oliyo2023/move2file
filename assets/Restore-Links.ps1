<#
.SYNOPSIS
重装系统专用：一键恢复软链接脚本 (由 move2file 生成)
.DESCRIPTION
读取同目录下的 LinkRecords.txt (每行格式: 源路径|目标路径)，
为每一条记录在源路径处创建指向目标路径的目录联接 (Junction)。
需以管理员身份运行。
#>

$principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Start-Process powershell -ArgumentList "-NoProfile -ExecutionPolicy Bypass -File `"$PSCommandPath`"" -Verb RunAs
    exit
}

$ScriptDir = Split-Path -Parent $PSCommandPath
if ([string]::IsNullOrEmpty($ScriptDir)) { $ScriptDir = $PWD.Path }
$LogPath = Join-Path $ScriptDir "LinkRecords.txt"

Write-Host "========== 正在一键恢复系统软链接 ==========" -ForegroundColor Cyan
if (-not (Test-Path $LogPath)) {
    Write-Host "❌ 找不到配置文件: $LogPath" -ForegroundColor Red
    pause; exit
}

$lines = Get-Content $LogPath -Encoding UTF8
foreach ($line in $lines) {
    if ([string]::IsNullOrWhiteSpace($line)) { continue }
    $parts = $line -split '\|'
    if ($parts.Length -ne 2) { continue }

    $SourcePath = $parts[0]
    $TargetPath = $parts[1]

    Write-Host "-> 准备恢复: $SourcePath" -ForegroundColor Yellow

    if (-not (Test-Path $TargetPath)) {
        Write-Host "   ⚠️ 目标数据不存在(可能是硬盘没插或盘符变了)，跳过: $TargetPath" -ForegroundColor Red
        continue
    }

    # 处理源盘现有的干扰文件
    if (Test-Path $SourcePath) {
        $item = Get-Item $SourcePath -Force
        if ($item.LinkType) {
            Write-Host "   ✅ 链接已存在，无需操作。" -ForegroundColor Green
            continue
        } else {
            Write-Host "   ⚠️ 发现源盘有实体文件夹(可能是软件重新生成的空缓存)，正在清理或改名..." -ForegroundColor Yellow
            try {
                cmd.exe /c "rd /s /q `"$SourcePath`"" 2>$null
                if (Test-Path $SourcePath) {
                    Rename-Item -Path $SourcePath -NewName "$($item.Name)_old_$(Get-Date -f 'yyyyMMdd_HHmmss')" -Force | Out-Null
                }
            } catch { }
        }
    }

    # 创建父目录(如果不存在)
    $TargetParent = Split-Path $SourcePath -Parent
    if (-not (Test-Path -Path $TargetParent)) {
        New-Item -ItemType Directory -Path $TargetParent -Force | Out-Null
    }

    # 建立链接
    try {
        New-Item -ItemType Junction -Path $SourcePath -Target $TargetPath | Out-Null
        Write-Host "   ✅ 链接恢复成功！" -ForegroundColor Green
    } catch {
        Write-Host "   ❌ 链接恢复失败: $($_.Exception.Message)" -ForegroundColor Red
    }
}
Write-Host "============================================" -ForegroundColor Cyan
pause
