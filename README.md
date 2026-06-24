# move2file

Windows 目录安全转移工具 —— 把 C 盘的目录（例如 `C:\Users\O_O\.cache`）
**安全地搬到 E 盘**，并在原位置建一个**目录联接（Junction）**，既释放了
C 盘空间，又让软件照常运行。附带**灾备恢复记录**与**一键恢复脚本**。

本项目是原 PowerShell 脚本 `Move-ToEDrive.ps1` 的 **Go 语言重写版**，
编译成单个可执行文件，零运行时依赖。

## 功能

| 步骤 | 说明 |
|------|------|
| ① 自动提权 | 检测到未以管理员运行时，通过 UAC（`runas`）重新拉起自身 |
| ② 输入校验 | 校验源路径、目标盘符是否存在；源路径是否已是链接 |
| ③ 路径转换 | `C:\Users\O_O\.cache` → `E:\O_O\.cache`（剥离 `\Users\` 层）；非 Users 路径仅替换盘符 |
| ④ 多线程复制 | Go 并发复制整棵目录树，保留修改时间，**跳过子链接**（等价 robocopy `/XJ`） |
| ⑤ 改名备份 | 原目录重命名为 `xxx_backup_时间戳`，**不直接删除** |
| ⑥ 建立联接 | 通过 Windows 重分析点 API 原生创建 Junction |
| ⑦ 确认 / 回滚 | 测试通过才删备份；任意异常可一键回滚到原始状态 |
| ⑧ 灾备记录 | 写入 `LinkRecords.txt`，生成 `Restore-Links.ps1`，重装系统后一键还原 |

## 构建

```bash
# 需要 Go 1.21+（本项目在 Go 1.26 上验证通过）
go build -o move2file.exe .
```

跨编译到 Windows（例如在 Linux/macOS 上）：

```bash
GOOS=windows GOARCH=amd64 go build -o move2file.exe .
```

## 使用

### 交互模式（双击 exe 即可）

```bash
./move2file.exe
```

按提示输入要转移的文件夹完整路径，确认后等待复制与建链，最后测试软件
是否正常，再决定**删除备份**还是**回滚**。

### 命令行 / 自动化模式

```bash
# 转移指定目录到 E 盘（仍会弹出确认）
move2file.exe -src "C:\Users\O_O\.cache"

# 完全自动：不询问，成功后自动删除备份
move2file.exe -src "C:\Users\O_O\.cache" -drive E -y -commit

# 自动但保留备份（更安全，确认无误后手动删）
move2file.exe -src "C:\Users\O_O\.cache" -y

# 指定记录/恢复脚本的输出目录
move2file.exe -src "C:\Users\O_O\.cache" -out E:\Backups
```

| 参数 | 默认 | 说明 |
|------|------|------|
| `-src` | （空） | 要转移的源文件夹完整路径；省略则在交互模式提示输入 |
| `-drive` | `E` | 目标盘符 |
| `-workers` | `16` | 复制并发线程数 |
| `-y` | `false` | 跳过交互确认（非交互模式；默认保留备份） |
| `-commit` | `false` | 配合 `-y`：成功后自动删除备份目录 |
| `-out` | 当前目录 | `LinkRecords.txt` / `Restore-Links.ps1` 的输出目录 |
| `-restore` | `false` | 恢复模式：读取 `LinkRecords.txt` 重建所有链接 |

### 重装系统后一键恢复

转移成功后，工具会在输出目录生成：

- `LinkRecords.txt` —— 所有 `源路径|目标路径` 记录
- `Restore-Links.ps1` —— 灾备恢复脚本

两种恢复方式任选其一：

```bash
# 方式 A：用本工具（推荐）
move2file.exe -restore -out E:\Backups

# 方式 B：用生成的 PowerShell 脚本（无需 Go 环境）
#   右键 Restore-Links.ps1 → “使用 PowerShell 运行”（会自动请求管理员权限）
```

## 与原 PowerShell 版的差异

| 方面 | PowerShell 版 | Go 版 |
|------|--------------|-------|
| 复制引擎 | 调用 `robocopy /MT:16` | 原生 Go 并发复制（worker pool + 原子写入） |
| 建立链接 | `New-Item -ItemType Junction` | 直接调用 `DeviceIoControl` + 重分析点 API |
| 提权 | `Start-Process -Verb RunAs` | `windows.ShellExecute` + `runas` |
| 部署 | 需系统带 PowerShell | **单个 exe，零依赖** |
| 跳过子链接 | `robocopy /XJ` | 遍历时跳过 `ModeSymlink` |
| 恢复方式 | 仅 PS1 脚本 | **Go `-restore` 子命令** + 仍生成 PS1 脚本 |
| 自动化 | 仅交互 | 支持 `-src/-drive/-y/-commit` 全命令行 |
| 路径转换 | 与原版一致（剥离 `\Users\`） | 同 |

## 项目结构

```
move2file/
├── main.go                 # 入口、交互流程、CLI、恢复模式
├── pathconv.go             # 路径规范化与目标转换逻辑
├── copier.go               # 并发目录树复制
├── restore.go              # 记录读写、恢复脚本生成（go:embed）
├── color.go                # ANSI 颜色辅助
├── elevate_windows.go      # 管理员检测与 UAC 提权
├── elevate_other.go        # 非 Windows 桩
├── junction_windows.go     # Junction（重分析点）创建
├── junction_other.go       # 非 Windows 桩
├── console_windows.go      # 启用 Windows 终端 ANSI
├── console_other.go        # 非 Windows 桩
├── assets/
│   └── Restore-Links.ps1   # 内嵌的灾备恢复脚本
├── *_test.go               # 单元/集成测试
├── go.mod / go.sum
└── Move-ToEDrive.ps1       # 原 PowerShell 版（保留）
```

## 测试

```bash
go test ./...
```

覆盖：路径转换、路径规范化、并发复制 + 记录 + 恢复脚本生成（端到端往返）、
以及**真实 Junction 的创建 / 读取 / 安全删除**（验证删链接不会误删目标数据）。

## 许可

沿袭原脚本用途，供个人/运维使用。
