<#
.SYNOPSIS
终极版：自动转移 C 盘目录到 E 盘 (硬编码剥离 Users 层级)，支持无损回滚。
操作成功后自动生成恢复记录(txt)与恢复脚本(ps1)，供重装系统后一键还原链接。
#>

# 1. 请求管理员权限
$principal = New-Object Security.Principal.WindowsPrincipal([Security.Principal.WindowsIdentity]::GetCurrent())
if (-not $principal.IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
    Write-Warning "此操作需要管理员权限，正在尝试重新以管理员身份运行..."
    Start-Sleep -Seconds 1
    Start-Process powershell -ArgumentList "-NoProfile -ExecutionPolicy Bypass -File `"$PSCommandPath`"" -Verb RunAs
    exit
}

# ----------------- 配置区 -----------------
$TargetDrive = "E"  # 目标盘符

# 获取当前脚本所在目录 (作为日志和恢复脚本的保存地)
$ScriptDir = Split-Path -Parent $PSCommandPath
if ([string]::IsNullOrEmpty($ScriptDir)) { $ScriptDir = $PWD.Path }

$LogPath = Join-Path $ScriptDir "LinkRecords.txt"
$RestoreScriptPath = Join-Path $ScriptDir "Restore-Links.ps1"
# ------------------------------------------

Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host " Windows 目录安全转移脚本 (带灾备恢复与路径优化) " -ForegroundColor Cyan
Write-Host "==========================================================" -ForegroundColor Cyan
Write-Host ""

$SourcePath = Read-Host "请输入要转移的文件夹完整路径 (例如 C:\Users\O_O\.cache)"
# 规范化路径：去掉引号和末尾斜杠，并统一把正斜杠替换为反斜杠
$SourcePath = $SourcePath.Trim('"').Trim("'").TrimEnd('\').TrimEnd('/')
$SourcePath = $SourcePath -replace '/', '\'

# 2. 基础检查
if (-not (Test-Path -Path $SourcePath)) {
    Write-Host "❌ 错误: 找不到源路径 [$SourcePath]。" -ForegroundColor Red
    pause; exit
}

if (-not (Test-Path "${TargetDrive}:\")) {
    Write-Host "❌ 错误: 找不到目标盘符 [${TargetDrive} 盘]，请检查硬盘。" -ForegroundColor Red
    pause; exit
}

if ((Get-Item $SourcePath).LinkType) {
    Write-Host "❌ 提示: [$SourcePath] 已经是一个链接，不需要重复操作。" -ForegroundColor Yellow
    pause; exit
}

# 3. 目标路径转换核心逻辑 (硬编码替换 C:\Users\ 为 E:\)
if ($SourcePath -match '(?i)^[a-zA-Z]:\\Users\\') {
    # 匹配到包含 \Users\ 的路径，直接把 盘符:\Users\ 替换为 E:\ 
    # 例如：C:\Users\O_O\.cache -> E:\O_O\.cache
    $TargetPath = $SourcePath -replace '(?i)^[a-zA-Z]:\\Users\\', "${TargetDrive}:\"
} else {
    # 如果输入的不是 Users 目录(比如 C:\ProgramData\X)，则按常规只替换盘符
    $TargetPath = $SourcePath -replace '(?i)^[a-zA-Z]:', "${TargetDrive}:"
}

Write-Host "`n即将在 E 盘创建副本并进行替换..." -ForegroundColor Yellow
$confirm = Read-Host "确认继续吗？(输入 Y 继续，其他键退出)"
if ($confirm -notmatch '^[Yy]$') { exit }

# 4. 创建目标目录并复制
$TargetParent = Split-Path $TargetPath -Parent
if (-not (Test-Path -Path $TargetParent)) {
    New-Item -ItemType Directory -Path $TargetParent -Force | Out-Null
}

Write-Host "`n[1/4] 正在使用多线程高速复制文件到 E 盘，请耐心等待..." -ForegroundColor Cyan
$RoboArgs = @($SourcePath, $TargetPath, "/E", "/COPY:DAT", "/XJ", "/MT:16", "/R:1", "/W:1", "/NFL", "/NDL")
& robocopy $RoboArgs

if ($LASTEXITCODE -ge 8) {
    Write-Host "`n❌ 复制过程中出现严重错误！请关闭占用软件后重试。" -ForegroundColor Red
    pause; exit
}

# 5. 原目录改名备份
$FolderName = Split-Path $SourcePath -Leaf
$ParentPath = Split-Path $SourcePath -Parent
$BackupName = $FolderName + "_backup_" + (Get-Date -Format "yyyyMMdd_HHmmss")
$BackupFullPath = Join-Path $ParentPath $BackupName

Write-Host "`n[2/4] 复制完成！正在将 C 盘原目录改名备份为 [$BackupName]..." -ForegroundColor Cyan
try {
    Rename-Item -Path $SourcePath -NewName $BackupName -ErrorAction Stop
} catch {
    Write-Host "❌ 无法重命名原文件夹，说明里面的文件正被某个后台软件偷偷占用！" -ForegroundColor Red
    pause; exit
}

# 6. 创建目录联接
Write-Host "[3/4] 正在原位置创建指向 E 盘的快捷链接..." -ForegroundColor Cyan
New-Item -ItemType Junction -Path $SourcePath -Target $TargetPath | Out-Null

# 7. 进入人工测试与确认环节
Write-Host "`n==========================================================" -ForegroundColor Green
Write-Host " 🎉 链接已建立！请测试软件/AI模型是否正常运行。" -ForegroundColor Green
Write-Host " C 盘备份: $BackupFullPath" -ForegroundColor Yellow
Write-Host " E 盘目标: $TargetPath" -ForegroundColor Magenta  # 这里会显示 E:\O_O\.cache
Write-Host "==========================================================" -ForegroundColor Green

$testResult = Read-Host "`n测试正常请输入[Y]删除C盘备份并写入记录；有问题输入[N]一键回滚 (Y/N)"

if ($testResult -match '^[Yy]$') {
    # 确认成功，清理备份
    Write-Host "`n正在删除 C 盘备份文件释放空间..." -ForegroundColor Cyan
    cmd.exe /c "rd /s /q `"$BackupFullPath`""
    
    Write-Host "正在写入灾备恢复记录..." -ForegroundColor Cyan
    # 将转移成功的路径记录写入 txt 文本，使用竖线 | 作为分隔符
    "$SourcePath|$TargetPath" | Out-File -FilePath $LogPath -Append -Encoding UTF8

    # 自动生成对应的恢复脚本 (如果还不存在)
    if (-not (Test-Path $RestoreScriptPath)) {
        $RestoreScriptContent = @'
<#
.SYNOPSIS
重装系统专用：一键恢复软链接脚本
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

    # 处理C盘现有的干扰文件
    if (Test-Path $SourcePath) {
        $item = Get-Item $SourcePath -Force
        if ($item.LinkType) {
            Write-Host "   ✅ 链接已存在，无需操作。" -ForegroundColor Green
            continue
        } else {
            Write-Host "   ⚠️ 发现C盘有实体文件夹(可能是软件重新生成的空缓存)，正在清理或改名..." -ForegroundColor Yellow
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
'@
        $RestoreScriptContent | Out-File -FilePath $RestoreScriptPath -Encoding UTF8
    }
    
    Write-Host "✅ 备份彻底清理完成！" -ForegroundColor Green
    Write-Host "✅ 链接记录已追加至: $LogPath" -ForegroundColor Green
    Write-Host "✅ 灾备恢复脚本已生成: $RestoreScriptPath" -ForegroundColor Green
    Write-Host "💡 建议将这两个生成的文件与模型数据一起妥善保存在 E 盘！" -ForegroundColor Magenta

} else {
    # 回滚
    Write-Host "`n🔄 正在执行回滚，为您还原系统状态..." -ForegroundColor Yellow
    Remove-Item -Path $SourcePath -Force | Out-Null
    Rename-Item -Path $BackupFullPath -NewName $FolderName | Out-Null
    Write-Host "✅ C盘的文件夹已恢复原状，没有丢失任何数据！" -ForegroundColor Green
}

pause