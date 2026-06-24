package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	enableANSI()
	stripElevatedMarker() // drop our internal elevation marker before flag.Parse

	var (
		flagSrc       string
		flagDrive     string
		flagYes       bool
		flagCommit    bool
		flagWorkers   int
		flagRestore   bool
		flagDebugElev bool
		flagOutDir    string
	)
	flag.StringVar(&flagSrc, "src", "", "要转移的源文件夹完整路径 (例如 C:\\Users\\O_O\\.cache)；省略则自动扫描用户目录弹出菜单")
	flag.StringVar(&flagDrive, "drive", "E", "目标盘符 (默认 E)")
	flag.BoolVar(&flagYes, "y", false, "跳过交互确认 (非交互模式; 默认保留备份不自动删除)")
	flag.BoolVar(&flagCommit, "commit", false, "配合 -y 使用: 转移成功后自动删除备份目录")
	flag.IntVar(&flagWorkers, "workers", 16, "复制并发线程数")
	flag.BoolVar(&flagRestore, "restore", false, "恢复模式: 读取 LinkRecords.txt 重建所有链接")
	flag.BoolVar(&flagDebugElev, "debug-elevated", false, "诊断: 打印当前是否为管理员权限后退出")
	flag.StringVar(&flagOutDir, "out", "", "LinkRecords.txt 与 Restore-Links.ps1 的输出目录 (默认当前目录)")
	flag.Usage = printUsage
	flag.Parse()

	drive := normalizeDrive(flagDrive)
	outDir := resolveOutDir(flagOutDir)

	if flagDebugElev {
		fmt.Printf("IsElevated() = %v\n", IsElevated())
		fmt.Printf("hasElevatedMarker() = %v\n", hasElevatedMarker())
		return
	}

	if flagRestore {
		runRestore(outDir)
		return
	}

	// 1. 请求管理员权限（带防无限循环保护）
	if !IsElevated() {
		// 防循环：如果本进程已是提权重启后的子进程却仍未取得管理员权限，
		// 说明提权确实失败了（UAC 被拒绝/被策略禁用）。此时绝不再重试，
		// 否则会无限弹窗。
		if hasElevatedMarker() {
			fmt.Println(red("❌ 无法获取管理员权限（UAC 可能被拒绝或被组策略禁用）。"))
			fmt.Println(yellow("   请右键 move2file.exe → 选择「以管理员身份运行」。"))
			pause()
			return
		}
		fmt.Println(yellow("此操作需要管理员权限，正在尝试以管理员身份重新运行..."))
		time.Sleep(time.Second)
		if err := RelaunchAsAdmin(); err != nil {
			fmt.Println(red("❌ 无法以管理员身份启动: " + err.Error()))
			pause()
		}
		return
	}

	printBanner(drive)

	// 校验目标盘符
	if _, err := os.Stat(drive + `:\`); err != nil {
		fmt.Println(red("❌ 错误: 找不到目标盘符 [" + drive + " 盘]，请检查硬盘。"))
		pause()
		return
	}

	ctx := context.Background()

	// 2. 确定要转移的源目录列表
	var targets []string
	if flagSrc != "" {
		targets = []string{NormalizePath(flagSrc)}
	} else {
		picked, manual, quit := runMenuSelection(ctx, drive)
		if quit {
			return
		}
		if manual {
			fmt.Print("请输入要转移的文件夹完整路径 (例如 C:\\Users\\O_O\\.cache): ")
			targets = []string{NormalizePath(readLine())}
		} else {
			targets = picked
		}
	}
	if len(targets) == 0 {
		return
	}

	runMovePipeline(ctx, targets, drive, outDir, flagWorkers, flagYes, flagCommit)
}

// runRestore reads LinkRecords.txt and rebuilds every recorded junction.
func runRestore(outDir string) {
	fmt.Println(cyan("========== 正在一键恢复系统软链接 (Go 版) =========="))
	recs, err := readRecords(outDir)
	if err != nil {
		fmt.Println(red("❌ 找不到或无法读取记录文件: " + recordPath(outDir) + " (" + err.Error() + ")"))
		pause()
		return
	}
	if len(recs) == 0 {
		fmt.Println(yellow("⚠️ 记录文件中没有可恢复的条目: " + recordPath(outDir)))
		pause()
		return
	}

	ok, fail := 0, 0
	for _, r := range recs {
		src, dst := r[0], r[1]
		fmt.Println(yellow("-> 准备恢复: " + src))

		if _, err := os.Stat(dst); err != nil {
			fmt.Println(red("   ⚠️ 目标数据不存在(可能是硬盘没插或盘符变了)，跳过: " + dst))
			fail++
			continue
		}
		if _, err := os.Lstat(src); err == nil {
			if isLink(src) {
				fmt.Println(green("   ✅ 链接已存在，无需操作。"))
				ok++
				continue
			}
			fmt.Println(yellow("   ⚠️ 源路径存在实体文件夹，正在清理或改名..."))
			if err := os.RemoveAll(src); err != nil {
				old := src + "_old_" + time.Now().Format("20060102_150405")
				_ = os.Rename(src, old)
			}
		}
		_ = os.MkdirAll(filepath.Dir(src), 0777)
		if err := CreateJunction(dst, src); err != nil {
			fmt.Println(red("   ❌ 链接恢复失败: " + err.Error()))
			fail++
			continue
		}
		fmt.Println(green("   ✅ 链接恢复成功！"))
		ok++
	}
	fmt.Println(cyan("============================================"))
	fmt.Println(green(fmt.Sprintf("恢复完成: 成功 %d, 失败/跳过 %d", ok, fail)))
	pause()
}

// ---------- helpers ----------

func isLink(p string) bool {
	fi, err := os.Lstat(p)
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeSymlink != 0
}

func resolveOutDir(flagDir string) string {
	if flagDir != "" {
		if abs, err := filepath.Abs(flagDir); err == nil {
			return abs
		}
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	// Elevated processes sometimes land in System32; fall back to the
	// executable's directory in that case so generated files stay together.
	if isSystemDir(cwd) {
		if exe, err := os.Executable(); err == nil {
			return filepath.Dir(exe)
		}
	}
	return cwd
}

func isSystemDir(p string) bool {
	lp := strings.ToLower(filepath.Clean(p))
	return lp == `c:\windows\system32` || strings.Contains(lp, `\windows\system`)
}

func printBanner(drive string) {
	fmt.Println(cyan("=========================================================="))
	fmt.Println(cyan(" Windows 目录安全转移工具 (Go 版) - 带灾备恢复与路径优化  "))
	fmt.Println(cyan(" 目标盘符: " + drive + ":                                       "))
	fmt.Println(cyan("=========================================================="))
	fmt.Println()
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "move2file - Windows 目录安全转移工具 (Go 版)")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "用法:")
	fmt.Fprintln(os.Stderr, "  move2file [flags]            交互式转移目录 (默认)")
	fmt.Fprintln(os.Stderr, "  move2file -restore           读取 LinkRecords.txt 重建链接")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "常用 flags:")
	flag.PrintDefaults()
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "示例:")
	fmt.Fprintln(os.Stderr, "  move2file -src \"C:\\Users\\O_O\\.cache\" -drive E")
	fmt.Fprintln(os.Stderr, "  move2file -src \"C:\\Users\\O_O\\.cache\" -y -commit  # 全自动")
	fmt.Fprintln(os.Stderr, "  move2file -restore -out E:\\Backups")
}

func readLine() string {
	r := bufio.NewReader(os.Stdin)
	s, _ := r.ReadString('\n')
	return strings.TrimRight(s, "\r\n")
}

func confirmYes() bool {
	s := strings.TrimSpace(readLine())
	return len(s) > 0 && (s[0] == 'y' || s[0] == 'Y')
}

func pause() {
	fmt.Println()
	fmt.Print("按 Enter 键退出...")
	_ = readLine()
}
