package main

import (
	"fmt"
	"strconv"
	"strings"
)

// selectable marks discovered items that are shown with a menu number.
// Already-linked and missing entries are printed (informational) but only
// movable real directories get a selectable index, so the user can never
// pick something non-actionable by accident.
type menuItem struct {
	d   discovered
	num int // 0 = informational row, >0 = selectable number
}

// buildMenu assigns numbers to movable entries and returns the rendered
// items plus the count of selectable rows.
func buildMenu(items []discovered) ([]menuItem, int) {
	var rows []menuItem
	n := 0
	for _, d := range items {
		mi := menuItem{d: d}
		if d.exists && !d.isLink {
			n++
			mi.num = n
		}
		rows = append(rows, mi)
	}
	return rows, n
}

// printMenu renders the candidate list. Returns selectable count.
func printMenu(home string, items []discovered) int {
	rows, n := buildMenu(items)

	fmt.Println()
	fmt.Println(cyan("已检测到用户目录: " + home))
	fmt.Println(cyan("已扫描常见可转移目录 (按占用空间排序):"))
	fmt.Println()
	fmt.Printf("  %-6s %-10s %12s   %s\n", "序号", "状态", "大小", "路径  ·  说明")
	fmt.Println("  " + strings.Repeat("-", 64))
	for _, mi := range rows {
		d := mi.d
		var num, status, sizeStr string
		switch {
		case !d.exists:
			num, status, sizeStr = "", "✖", "(不存在)"
		case d.isLink:
			num, status, sizeStr = "", "🔗已链接", "—"
		default:
			num = fmt.Sprintf("[%d]", mi.num)
			status = "📁可转移"
			sizeStr = humanBytes(d.size)
		}
		caution := ""
		if d.caution {
			caution = "  ⚠️需谨慎"
		}
		fmt.Printf("  %-6s %-10s %12s   %s  ·  %s%s\n",
			num, status, sizeStr, d.path, d.label, caution)
	}
	fmt.Println()
	fmt.Println("  提示: 可输入多个序号，用逗号分隔，例如  1,3,4")
	fmt.Println("  其他操作:  m = 手动输入路径   r = 重新扫描   q = 退出")
	return n
}

// menuAction is the parsed result of the user's menu input.
type menuAction struct {
	kind    string // "select", "manual", "rescan", "quit"
	indices []int  // for "select": 1-based numbers
}

// readMenuAction reads and validates the user's selection against the
// selectable count, re-prompting on invalid input.
func readMenuAction(max int) menuAction {
	for {
		fmt.Print("\n请选择: ")
		s := strings.TrimSpace(readLine())
		if s == "" {
			continue
		}
		switch s[0] {
		case 'q', 'Q':
			return menuAction{kind: "quit"}
		case 'r', 'R':
			return menuAction{kind: "rescan"}
		case 'm', 'M':
			return menuAction{kind: "manual"}
		}
		// numeric selection list
		var nums []int
		ok := true
		for _, part := range strings.Split(s, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			n, err := strconv.Atoi(part)
			if err != nil || n < 1 || n > max {
				ok = false
				break
			}
			// dedup
			seen := false
			for _, e := range nums {
				if e == n {
					seen = true
					break
				}
			}
			if !seen {
				nums = append(nums, n)
			}
		}
		if ok && len(nums) > 0 {
			return menuAction{kind: "select", indices: nums}
		}
		fmt.Println(red("  无效输入，请输入菜单中的序号 (如 1 或 1,3,4)，或 m/r/q。"))
	}
}

// pickByNumbers resolves 1-based selection numbers back to discovered entries.
func pickByNumbers(items []discovered, nums []int) []discovered {
	rows, _ := buildMenu(items)
	var picked []discovered
	for _, n := range nums {
		count := 0
		for _, mi := range rows {
			if mi.num == 0 {
				continue
			}
			if mi.num == n {
				picked = append(picked, mi.d)
				break
			}
			count++
		}
		_ = count
	}
	return picked
}
