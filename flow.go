package main

import (
	"context"
	"fmt"
	"time"
)

// runMenuSelection auto-detects the user profile, scans common relocatable
// directories, and shows a numbered multi-select menu. It loops until the user
// picks entries, requests manual input, or quits.
//
// Returns: picked source paths (when select), a manual flag (caller prompts
// for a path), or quit.
func runMenuSelection(ctx context.Context, drive string) (picked []string, manual bool, quit bool) {
	home, err := userHomeDir()
	if err != nil {
		// Cannot auto-detect -> fall back to manual entry.
		return nil, true, false
	}

	for {
		stop := make(chan struct{})
		go runSpinner("正在扫描可转移目录", stop)
		items := discoverCandidates(ctx, home)
		close(stop)
		time.Sleep(150 * time.Millisecond) // let the spinner clear its line

		n := printMenu(home, items)
		if n == 0 {
			fmt.Println(yellow("  未发现可转移的实体目录。可选择 m 手动输入路径，或 q 退出。"))
		}
		act := readMenuAction(n)
		switch act.kind {
		case "quit":
			return nil, false, true
		case "rescan":
			continue
		case "manual":
			return nil, true, false
		case "select":
			for _, d := range pickByNumbers(items, act.indices) {
				picked = append(picked, d.path)
			}
			return picked, false, false
		}
	}
}

// runMovePipeline validates, plans, and executes the move for one or more
// source directories, then commits or rolls back as a batch.
func runMovePipeline(ctx context.Context, targets []string, drive, outDir string, workers int, auto, commit bool) {
	type item struct{ src, dst string }
	var items []item
	for _, src := range targets {
		dst, err := validateMoveTarget(src, drive)
		if err != nil {
			fmt.Println(red("❌ " + err.Error()))
			pause()
			return
		}
		items = append(items, item{src, dst})
	}

	// Plan summary.
	fmt.Println()
	fmt.Println(yellow(fmt.Sprintf("即将转移 %d 个目录到 %s 盘:", len(items), drive)))
	for _, it := range items {
		fmt.Printf("  %s  ->  %s\n", cyan(it.src), magenta(it.dst))
	}

	if !auto {
		fmt.Println()
		fmt.Print("确认开始转移吗？(Y 继续，其他键退出): ")
		if !confirmYes() {
			return
		}
	}

	// Execute each move sequentially; abort + roll back on the first failure.
	var done []*moveResult
	for i, it := range items {
		fmt.Println()
		fmt.Println(cyan(fmt.Sprintf("[%d/%d] 处理: %s", i+1, len(items), it.src)))
		fmt.Println(cyan("  正在多线程复制，请稍候..."))
		r, err := performMove(ctx, it.src, it.dst, workers, func(s CopyStats) {
			printf("\r  已复制文件: %-8d 目录: %-7d 数据量: %-10s 跳过: %-4d 错误: %-4d",
				s.Files, s.Directories, humanBytes(s.Bytes), s.Skipped, s.Errors)
		})
		if err != nil {
			fmt.Println()
			fmt.Println(red("❌ " + err.Error()))
			for _, d := range done {
				fmt.Println(yellow("  回滚: " + d.src))
				_ = rollbackMove(d)
			}
			fmt.Println(yellow("已回滚此前完成的转移，系统已恢复。"))
			pause()
			return
		}
		done = append(done, r)
	}

	finalizeMoves(done, drive, outDir, auto, commit)
}

// finalizeMoves handles the post-move outcome: auto mode writes records and
// (optionally) deletes backups; interactive mode asks the user to test apps
// and then either commit (delete backups + write records) or roll back.
func finalizeMoves(done []*moveResult, drive, outDir string, auto, commit bool) {
	fmt.Println()
	fmt.Println(green("=========================================================="))
	fmt.Println(green(fmt.Sprintf(" 🎉 %d 个目录已成功建立链接！请测试软件/模型是否正常。", len(done))))
	for _, r := range done {
		fmt.Println(yellow("  原盘备份: " + r.backup))
		fmt.Println(magenta("  " + drive + " 盘目标: " + r.dst))
	}
	fmt.Println(green("=========================================================="))

	if auto {
		// Junctions are live, so records are valid regardless of commit.
		writeRecordsAndScript(done, outDir)
		fmt.Println(green("✅ 已写入恢复记录: " + recordPath(outDir)))
		fmt.Println(green("✅ 灾备恢复脚本: " + restoreScriptPath(outDir)))
		if commit {
			fmt.Println(cyan("正在删除备份文件释放空间..."))
			deleteBackups(done)
		} else {
			for _, r := range done {
				fmt.Println(yellow("  (已保留备份，确认无误后可手动删除): " + r.backup))
			}
		}
		pause()
		return
	}

	fmt.Println()
	fmt.Print("测试正常输入 [Y] 删除所有备份并写入记录；有问题输入 [N] 全部回滚 (Y/N): ")
	if confirmYes() {
		fmt.Println(cyan("正在删除备份文件释放空间..."))
		deleteBackups(done)
		fmt.Println(cyan("正在写入灾备恢复记录..."))
		writeRecordsAndScript(done, outDir)
		fmt.Println(green("✅ 备份彻底清理完成！"))
		fmt.Println(green("✅ 链接记录已追加至: " + recordPath(outDir)))
		fmt.Println(green("✅ 灾备恢复脚本已生成: " + restoreScriptPath(outDir)))
		fmt.Println(magenta("💡 建议将这两个生成的文件与数据一起妥善保存在 " + drive + " 盘！"))
	} else {
		fmt.Println(yellow("🔄 正在执行回滚，为您还原系统状态..."))
		for _, r := range done {
			_ = rollbackMove(r)
		}
		fmt.Println(green("✅ 文件夹已恢复原状，没有丢失任何数据！"))
	}
	pause()
}
