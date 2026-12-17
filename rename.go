package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Format is the naming format the user picks.
type Format int

const (
	NameDate   Format = 1 // 名字_日期
	DateName   Format = 2 // 日期_名字
	NameNumber Format = 3 // 名字_号码
	NumberOnly Format = 4 // 号码
)

// FileInfo is one file found in the folder.
type FileInfo struct {
	Name    string    // original file name (no folder)
	Created time.Time // creation (birth) time
}

// Plan is one rename: Old -> New, both plain file names inside the folder.
type Plan struct {
	Old string
	New string
}

// ScanFiles lists regular files directly inside dir (no subfolders),
// skipping hidden files, sorted by creation time then name.
func ScanFiles(dir string) ([]FileInfo, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []FileInfo
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		files = append(files, FileInfo{Name: e.Name(), Created: creationTime(info)})
	}
	sort.SliceStable(files, func(i, j int) bool {
		if !files[i].Created.Equal(files[j].Created) {
			return files[i].Created.Before(files[j].Created)
		}
		return files[i].Name < files[j].Name
	})
	return files, nil
}

// NumberWidth returns how many digits to use for count files (minimum 2).
func NumberWidth(count int) int {
	w := len(strconv.Itoa(count))
	if w < 2 {
		w = 2
	}
	return w
}

// splitExt returns the extension ("photo.jpg" -> ".jpg").
func splitExt(name string) string {
	return filepath.Ext(name)
}

// BuildPlan computes the new names. files must already be sorted.
// existing holds names in the folder that are NOT being renamed
// (hidden files, subfolders...), which must never be overwritten.
func BuildPlan(files []FileInfo, format Format, name string, existing []string) []Plan {
	width := NumberWidth(len(files))
	type cand struct {
		stem, ext string
	}
	cands := make([]cand, len(files))
	for i, f := range files {
		ext := splitExt(f.Name)
		date := f.Created.Local().Format("2006-01-02")
		num := fmt.Sprintf("%0*d", width, i+1)
		var stem string
		switch format {
		case NameDate:
			stem = name + "_" + date
		case DateName:
			stem = date + "_" + name
		case NameNumber:
			stem = name + "_" + num
		case NumberOnly:
			stem = num
		}
		cands[i] = cand{stem, ext}
	}

	// macOS file systems are usually case-insensitive, so compare lowercased.
	key := func(s string) string { return strings.ToLower(s) }

	// Group by the name part only (ignoring extension): every file in a group
	// of 2+ gets _1, _2 ... in creation-time order (files are already sorted).
	want := map[string]int{}
	for _, c := range cands {
		want[key(c.stem)]++
	}
	// Names that single-file groups will keep as-is; suffixed names must avoid them.
	plain := map[string]bool{}
	for _, c := range cands {
		if want[key(c.stem)] == 1 {
			plain[key(c.stem+c.ext)] = true
		}
	}

	used := map[string]bool{}
	for _, e := range existing {
		used[key(e)] = true
	}

	plans := make([]Plan, len(files))
	counter := map[string]int{}
	for i, c := range cands {
		full := c.stem + c.ext
		var newName string
		if want[key(c.stem)] == 1 && !used[key(full)] {
			newName = full
		} else {
			for {
				counter[key(c.stem)]++
				try := fmt.Sprintf("%s_%d%s", c.stem, counter[key(c.stem)], c.ext)
				if !used[key(try)] && !plain[key(try)] {
					newName = try
					break
				}
			}
		}
		used[key(newName)] = true
		plans[i] = Plan{Old: files[i].Name, New: newName}
	}
	return plans
}

// Apply renames in two steps (old -> temp -> new) so that new names
// can't clash with old names that haven't been moved yet.
// If anything fails, it tries to put every file back.
func Apply(dir string, plans []Plan) error {
	stamp := strconv.FormatInt(time.Now().UnixNano(), 36)
	temps := make([]string, len(plans))
	for i := range plans {
		temps[i] = fmt.Sprintf(".gorename-%s-%d.tmp", stamp, i)
	}
	p := func(n string) string { return filepath.Join(dir, n) }

	// Step 1: old -> temp
	for i, pl := range plans {
		if err := os.Rename(p(pl.Old), p(temps[i])); err != nil {
			for j := i - 1; j >= 0; j-- {
				os.Rename(p(temps[j]), p(plans[j].Old))
			}
			return fmt.Errorf("重命名 %q 失败: %w", pl.Old, err)
		}
	}
	// Step 2: temp -> new (never overwrite)
	for i, pl := range plans {
		if _, err := os.Lstat(p(pl.New)); err == nil {
			err = fmt.Errorf("目标文件 %q 已存在", pl.New)
			rollback(dir, plans, temps, i)
			return err
		}
		if err := os.Rename(p(temps[i]), p(pl.New)); err != nil {
			rollback(dir, plans, temps, i)
			return fmt.Errorf("重命名为 %q 失败: %w", pl.New, err)
		}
	}
	return nil
}

// rollback restores original names; plans[:done] are already at New,
// the rest are still at their temp names.
func rollback(dir string, plans []Plan, temps []string, done int) {
	p := func(n string) string { return filepath.Join(dir, n) }
	for j := 0; j < done; j++ {
		os.Rename(p(plans[j].New), p(plans[j].Old))
	}
	for j := done; j < len(plans); j++ {
		os.Rename(p(temps[j]), p(plans[j].Old))
	}
}
