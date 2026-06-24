package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

// backupID guarantees unique backup directory names even when several moves
// run within the same second.
var backupID int64

func nextBackupID() int64 { return atomic.AddInt64(&backupID, 1) }

// moveResult records one completed move (junction already live).
type moveResult struct {
	src    string
	dst    string
	backup string
}

// validateMoveTarget checks that src exists and is not already a link, then
// returns the computed destination on the target drive.
func validateMoveTarget(src, drive string) (string, error) {
	if _, err := os.Lstat(src); err != nil {
		return "", fmt.Errorf("找不到源路径 [%s]", src)
	}
	if isLink(src) {
		return "", fmt.Errorf("[%s] 已经是一个链接，无需重复操作", src)
	}
	return ConvertTargetPath(src, drive), nil
}

// performMove copies src->dst, renames src to a timestamped backup, then
// creates a junction src->dst. On any failure it rolls back (restores the
// backup) and returns the error so the caller can stop cleanly.
func performMove(ctx context.Context, src, dst string, workers int, progress func(CopyStats)) (*moveResult, error) {
	if err := os.MkdirAll(filepath.Dir(dst), 0777); err != nil {
		return nil, fmt.Errorf("无法创建目标父目录: %w", err)
	}

	stats, err := CopyTree(ctx, src, dst, workers, progress)
	fmt.Println()
	if err != nil {
		return nil, fmt.Errorf("复制失败: %w", err)
	}
	fmt.Println(green(fmt.Sprintf("  复制完成: %d 个文件, %d 个目录, 共 %s",
		stats.Files, stats.Directories, humanBytes(stats.Bytes))))
	if stats.Skipped > 0 {
		fmt.Println(yellow(fmt.Sprintf("  ⚠️ 跳过 %d 个链接/重分析点 (等价 robocopy /XJ)。", stats.Skipped)))
	}

	// Rename the original into a uniquely-named backup.
	folderName := filepath.Base(src)
	backupName := fmt.Sprintf("%s_backup_%s_%d", folderName, time.Now().Format("20060102_150405"), nextBackupID())
	backup := filepath.Join(filepath.Dir(src), backupName)

	if err := os.Rename(src, backup); err != nil {
		return nil, fmt.Errorf("无法重命名原目录 (可能被占用): %w", err)
	}
	// Create the junction; restore the backup on failure.
	if err := CreateJunction(dst, src); err != nil {
		_ = os.Rename(backup, src)
		return nil, fmt.Errorf("创建链接失败: %w", err)
	}
	return &moveResult{src: src, dst: dst, backup: backup}, nil
}

// rollbackMove removes only the junction at src and restores the backup.
func rollbackMove(r *moveResult) error {
	_ = os.Remove(r.src) // junction only — does not touch the target
	return os.Rename(r.backup, r.src)
}

// deleteBackups removes every backup directory, warning on failure.
func deleteBackups(done []*moveResult) {
	for _, r := range done {
		if err := os.RemoveAll(r.backup); err != nil {
			fmt.Println(yellow("  ⚠️ 删除备份失败 (可能被占用)，请稍后手动删除: " + r.backup))
		}
	}
}

// writeRecordsAndScript appends a record per move and ensures the restore
// script exists next to them.
func writeRecordsAndScript(done []*moveResult, outDir string) {
	for _, r := range done {
		if err := AppendRecord(outDir, r.src, r.dst); err != nil {
			fmt.Println(red("写入恢复记录失败 (" + r.src + "): " + err.Error()))
		}
	}
	if err := GenerateRestoreScript(outDir); err != nil {
		fmt.Println(red("生成恢复脚本失败: " + err.Error()))
	}
}
