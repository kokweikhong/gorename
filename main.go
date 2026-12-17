package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

var in = bufio.NewReader(os.Stdin)

func ask(prompt string) string {
	fmt.Print(prompt)
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		fmt.Println("\n已退出。")
		os.Exit(0)
	}
	return strings.TrimSpace(line)
}

// cleanPath handles paths typed or dragged from Finder:
// quotes, "\ " escapes and a leading ~.
func cleanPath(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && (s[0] == '\'' || s[0] == '"') && s[len(s)-1] == s[0] {
		s = s[1 : len(s)-1]
	}
	s = strings.ReplaceAll(s, `\ `, " ")
	if s == "~" || strings.HasPrefix(s, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			s = filepath.Join(home, s[1:])
		}
	}
	return s
}

func askFolder() string {
	for {
		dir := cleanPath(ask("请输入文件夹位置（可直接把文件夹拖进来）: "))
		if dir == "" {
			continue
		}
		st, err := os.Stat(dir)
		if err != nil || !st.IsDir() {
			fmt.Println("  ✗ 找不到这个文件夹，请重新输入。")
			continue
		}
		return dir
	}
}

func askFormat() Format {
	fmt.Println()
	fmt.Println("请选择命名格式：")
	fmt.Println("  1) 名字_创建日期   例: 旅行_2026-12-17.jpg")
	fmt.Println("  2) 创建日期_名字   例: 2026-12-17_旅行.jpg")
	fmt.Println("  3) 名字_号码       例: 旅行_01.jpg")
	fmt.Println("  4) 只有号码        例: 01.jpg")
	for {
		n, err := strconv.Atoi(ask("请输入 1-4: "))
		if err == nil && n >= 1 && n <= 4 {
			return Format(n)
		}
		fmt.Println("  ✗ 请输入 1、2、3 或 4。")
	}
}

func askName() string {
	for {
		name := ask("请输入名字: ")
		switch {
		case name == "":
			fmt.Println("  ✗ 名字不能为空。")
		case strings.ContainsAny(name, `/:`):
			fmt.Println("  ✗ 名字不能包含 / 或 :")
		case strings.HasPrefix(name, "."):
			fmt.Println("  ✗ 名字不能以 . 开头（会变成隐藏文件）。")
		default:
			return name
		}
	}
}

func main() {
	defer func() { ask("\n按回车键退出...") }()

	fmt.Println("=== gorename 批量重命名 ===")
	dir := askFolder()

	files, err := ScanFiles(dir)
	if err != nil {
		fmt.Println("  ✗ 扫描失败:", err)
		return
	}
	if len(files) == 0 {
		fmt.Println("这个文件夹里没有文件（不包括子文件夹和隐藏文件）。")
		return
	}
	fmt.Printf("\n找到 %d 个文件（不包括子文件夹）：\n", len(files))
	for i, f := range files {
		if i == 5 {
			fmt.Printf("  ... 还有 %d 个\n", len(files)-5)
			break
		}
		fmt.Println("  " + f.Name)
	}

	format := askFormat()
	name := ""
	if format != NumberOnly {
		name = askName()
	}

	// Names in the folder we are not renaming (subfolders, hidden files).
	entries, err := os.ReadDir(dir)
	if err != nil {
		fmt.Println("  ✗ 读取文件夹失败:", err)
		return
	}
	renaming := map[string]bool{}
	for _, f := range files {
		renaming[f.Name] = true
	}
	var existing []string
	for _, e := range entries {
		if !renaming[e.Name()] {
			existing = append(existing, e.Name())
		}
	}

	plans := BuildPlan(files, format, name, existing)
	fmt.Println("\n预览：")
	changed := 0
	for _, p := range plans {
		if p.Old != p.New {
			changed++
		}
		fmt.Printf("  %s  →  %s\n", p.Old, p.New)
	}
	if changed == 0 {
		fmt.Println("\n所有文件名都已经是这个格式，无需修改。")
		return
	}

	ans := strings.ToLower(ask(fmt.Sprintf("\n确认重命名这 %d 个文件？(y/n): ", len(plans))))
	if ans != "y" && ans != "yes" {
		fmt.Println("已取消，没有修改任何文件。")
		return
	}
	if err := Apply(dir, plans); err != nil {
		fmt.Println("  ✗ 出错，已尝试恢复原文件名:", err)
		return
	}
	fmt.Printf("✓ 完成！已重命名 %d 个文件。\n", len(plans))
}
