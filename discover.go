package main

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// candidateEntry describes a directory commonly worth relocating off the
// system drive. RelPath is relative to %USERPROFILE%.
type candidateEntry struct {
	relPath string
	label   string
	caution bool // true = 标记“需谨慎”
}

// defaultCandidates lists the usual space hogs under a Windows user profile:
// caches, package managers, and AI/ML model stores (the original script's
// examples mention .cache and AI models).
var defaultCandidates = []candidateEntry{
	// caches & model stores
	{relPath: ".cache", label: "通用缓存"},
	{relPath: `.cache\huggingface`, label: "HuggingFace 模型缓存"},
	{relPath: `.cache\torch`, label: "PyTorch 模型缓存"},
	{relPath: ".ollama", label: "Ollama 模型"},
	{relPath: ".conda", label: "Conda 环境"},
	// language package managers
	{relPath: ".cargo", label: "Rust Cargo"},
	{relPath: ".gradle", label: "Gradle 缓存"},
	{relPath: ".m2", label: "Maven 仓库"},
	{relPath: ".npm", label: "npm 缓存"},
	{relPath: ".bun", label: "Bun 缓存"},
	{relPath: ".pnpm-store", label: "pnpm store"},
	{relPath: ".nuget", label: "NuGet 包"},
	{relPath: ".docker", label: "Docker 配置"},
	{relPath: "go", label: "Go (GOPATH)"},
	// AppData\Local caches
	{relPath: `AppData\Local\pip\Cache`, label: "pip 缓存"},
	{relPath: `AppData\Local\npm-cache`, label: "npm-cache (Local)"},
	{relPath: `AppData\Local\Docker`, label: "Docker 数据 (Local)"},
	{relPath: `AppData\Local\Programs`, label: "已安装程序", caution: true},
	// editors
	{relPath: `.vscode\extensions`, label: "VSCode 扩展"},
	{relPath: ".cursor", label: "Cursor 数据"},
}

// discovered is a candidate resolved against the real profile path, enriched
// with whether it exists, whether it is already a link, and its byte size.
type discovered struct {
	candidateEntry
	path   string
	size   int64
	isLink bool
	exists bool
}

// userHomeDir returns the current user's profile directory
// (C:\Users\<name> on Windows). Under UAC elevation the env var is preserved,
// so this still points at the original user's profile.
func userHomeDir() (string, error) {
	return os.UserHomeDir()
}

// discoverCandidates stats every default candidate under home in parallel and
// returns them sorted: movable real directories first (largest first), then
// already-linked ones, then non-existent ones last.
func discoverCandidates(ctx context.Context, home string) []discovered {
	out := make([]discovered, len(defaultCandidates))
	var wg sync.WaitGroup
	for i, c := range defaultCandidates {
		wg.Add(1)
		go func(i int, c candidateEntry) {
			defer wg.Done()
			p := filepath.Join(home, c.relPath)
			d := discovered{candidateEntry: c, path: p}
			fi, err := os.Lstat(p)
			if err == nil {
				d.exists = true
				d.isLink = fi.Mode()&os.ModeSymlink != 0
				if !d.isLink && fi.IsDir() {
					d.size = dirSize(ctx, p)
				}
			}
			out[i] = d
		}(i, c)
	}
	wg.Wait()

	sort.SliceStable(out, func(i, j int) bool {
		if ar, br := menuRank(out[i]), menuRank(out[j]); ar != br {
			return ar < br
		}
		return out[i].size > out[j].size
	})
	return out
}

// menuRank orders results: 0 = movable dir, 1 = already linked, 2 = missing.
func menuRank(d discovered) int {
	if !d.exists {
		return 2
	}
	if d.isLink {
		return 1
	}
	return 0
}

// dirSize walks a directory tree (single-threaded) summing regular file sizes.
// Symlinks/reparse points are not followed so nested junctions don't inflate
// or double-count the total.
func dirSize(ctx context.Context, path string) int64 {
	var total int64
	_ = filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // skip unreadable entries
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		atomic.AddInt64(&total, info.Size())
		return nil
	})
	return atomic.LoadInt64(&total)
}

// runSpinner animates a small spinner on the current line until stop is
// closed, then clears the line. Used while scanning large directories.
func runSpinner(msg string, stop <-chan struct{}) {
	chars := `|/-\`
	for i := 0; ; i++ {
		select {
		case <-stop:
			fmtClearLine()
			return
		default:
			printf("\r\033[K%s %s", msg, string(chars[i%len(chars)]))
			time.Sleep(100 * time.Millisecond)
		}
	}
}
