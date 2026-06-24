package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// CopyStats accumulates progress counters during a copy operation. Fields are
// read/written atomically so they are safe to read from the progress callback.
type CopyStats struct {
	Files       int64
	Bytes       int64
	Directories int64
	Skipped     int64 // reparse points / symlinks skipped (matches robocopy /XJ)
	Errors      int64
}

type copyJob struct {
	src, dst string
	size     int64
}

// CopyTree copies the entire directory tree rooted at src into dst using a
// pool of worker goroutines. It recreates the directory structure, copies
// regular files concurrently, preserves modification times, and skips over
// reparse points / symlinks so nested junctions are not followed (matching
// robocopy's /XJ). progress, if non-nil, is invoked periodically with the
// latest CopyStats.
func CopyTree(ctx context.Context, src, dst string, workers int, progress func(CopyStats)) (*CopyStats, error) {
	if workers < 1 {
		workers = 1
	}
	var stats CopyStats

	if err := os.MkdirAll(dst, 0777); err != nil {
		return nil, fmt.Errorf("创建目标目录 %s: %w", dst, err)
	}

	jobs := make(chan copyJob, workers*4)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if ctx.Err() != nil {
					return
				}
				if err := copyFile(job.src, job.dst); err != nil {
					atomic.AddInt64(&stats.Errors, 1)
					fmt.Fprintf(os.Stderr, "\n  ! 复制失败 %s: %v\n", job.src, err)
				} else {
					atomic.AddInt64(&stats.Files, 1)
					atomic.AddInt64(&stats.Bytes, job.size)
				}
			}
		}()
	}

	// Progress reporter.
	done := make(chan struct{})
	if progress != nil {
		go func() {
			ticker := time.NewTicker(500 * time.Millisecond)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					progress(atomicLoadStats(&stats))
				case <-done:
					progress(atomicLoadStats(&stats))
					return
				}
			}
		}()
	}

	walkErr := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}

		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil // skip the root, dst was already created
		}

		info, err := d.Info()
		if err != nil {
			return err
		}
		mode := info.Mode()
		targetPath := filepath.Join(dst, rel)

		// Skip reparse points / symlinks (robocopy /XJ). Do not recurse
		// into them.
		if mode&os.ModeSymlink != 0 {
			atomic.AddInt64(&stats.Skipped, 1)
			if mode.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if mode.IsDir() {
			if err := os.MkdirAll(targetPath, mode.Perm()); err != nil {
				return fmt.Errorf("创建目录 %s: %w", targetPath, err)
			}
			atomic.AddInt64(&stats.Directories, 1)
			return nil
		}

		// Regular file: enqueue for a worker.
		jobs <- copyJob{src: path, dst: targetPath, size: info.Size()}
		return nil
	})

	close(jobs)
	wg.Wait()
	close(done)

	if walkErr != nil {
		return &stats, walkErr
	}
	// surface a non-fatal error if any file copy failed
	if stats.Errors > 0 {
		return &stats, fmt.Errorf("%d 个文件复制失败", stats.Errors)
	}
	return &stats, nil
}

// copyFile copies a single file atomically: data is written to a temp file in
// the destination directory, then renamed into place. Modification time and
// permissions are preserved.
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0777); err != nil {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	tmp := dst + ".move2file.tmp"
	out, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(dst)
		if err := os.Rename(tmp, dst); err != nil {
			_ = os.Remove(tmp)
			return err
		}
	}

	if mt := info.ModTime(); !mt.IsZero() {
		_ = os.Chtimes(dst, mt, mt)
	}
	return nil
}

func atomicLoadStats(s *CopyStats) CopyStats {
	return CopyStats{
		Files:       atomic.LoadInt64(&s.Files),
		Bytes:       atomic.LoadInt64(&s.Bytes),
		Directories: atomic.LoadInt64(&s.Directories),
		Skipped:     atomic.LoadInt64(&s.Skipped),
		Errors:      atomic.LoadInt64(&s.Errors),
	}
}

// humanBytes formats a byte count as a human-readable string.
func humanBytes(b int64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.2f %ciB", float64(b)/float64(div), "KMGTPE"[exp])
}
