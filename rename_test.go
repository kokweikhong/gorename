package main

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func TestNumberWidth(t *testing.T) {
	cases := map[int]int{1: 2, 9: 2, 99: 2, 100: 3, 999: 3, 1000: 4}
	for n, want := range cases {
		if got := NumberWidth(n); got != want {
			t.Errorf("NumberWidth(%d) = %d, want %d", n, got, want)
		}
	}
}

func day(d int) time.Time { return time.Date(2026, 12, d, 10, 0, 0, 0, time.Local) }

func names(plans []Plan) []string {
	var out []string
	for _, p := range plans {
		out = append(out, p.New)
	}
	return out
}

func eq(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestFormats(t *testing.T) {
	files := []FileInfo{{"a.jpg", day(1)}, {"b.PNG", day(2)}, {"c", day(3)}}
	eq(t, names(BuildPlan(files, NameDate, "旅行", nil)),
		[]string{"旅行_2026-12-01.jpg", "旅行_2026-12-02.PNG", "旅行_2026-12-03"})
	eq(t, names(BuildPlan(files, DateName, "旅行", nil)),
		[]string{"2026-12-01_旅行.jpg", "2026-12-02_旅行.PNG", "2026-12-03_旅行"})
	eq(t, names(BuildPlan(files, NameNumber, "旅行", nil)),
		[]string{"旅行_01.jpg", "旅行_02.PNG", "旅行_03"})
	eq(t, names(BuildPlan(files, NumberOnly, "", nil)),
		[]string{"01.jpg", "02.PNG", "03"})
}

func TestThreeDigits(t *testing.T) {
	var files []FileInfo
	for i := 0; i < 120; i++ {
		files = append(files, FileInfo{"f.txt", day(1)})
	}
	got := names(BuildPlan(files, NumberOnly, "", nil))
	if got[0] != "001.txt" || got[119] != "120.txt" {
		t.Fatalf("got %s ... %s", got[0], got[119])
	}
}

func TestSameDateDuplicates(t *testing.T) {
	files := []FileInfo{{"a.jpg", day(1)}, {"b.jpg", day(1)}, {"c.png", day(1)}}
	eq(t, names(BuildPlan(files, NameDate, "x", nil)),
		[]string{"x_2026-12-01_1.jpg", "x_2026-12-01_2.jpg", "x_2026-12-01_3.png"})
}

func at(d, h int) time.Time { return time.Date(2026, 12, d, h, 0, 0, 0, time.Local) }

func TestMixedTypesFollowTimeline(t *testing.T) {
	// Out of order on purpose; ScanFiles-style sorting by creation time first.
	files := []FileInfo{
		{"z.txt", at(1, 9)}, {"y.pdf", at(1, 8)}, {"x.jpg", at(1, 10)},
		{"w.jpg", at(2, 8)}, {"v.png", at(1, 7)},
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].Created.Before(files[j].Created) })
	eq(t, names(BuildPlan(files, DateName, "trip", nil)), []string{
		"2026-12-01_trip_1.png", "2026-12-01_trip_2.pdf", "2026-12-01_trip_3.txt",
		"2026-12-01_trip_4.jpg", "2026-12-02_trip.jpg",
	})
}

func TestDoesNotClashWithExisting(t *testing.T) {
	files := []FileInfo{{"a.jpg", day(1)}}
	eq(t, names(BuildPlan(files, NumberOnly, "", []string{"01.JPG"})),
		[]string{"01_1.jpg"})
}

func TestApplySwap(t *testing.T) {
	dir := t.TempDir()
	// "02.txt" must become "01.txt" and vice versa — needs the temp step.
	os.WriteFile(filepath.Join(dir, "02.txt"), []byte("first"), 0o644)
	os.WriteFile(filepath.Join(dir, "01.txt"), []byte("second"), 0o644)
	plans := []Plan{{"02.txt", "01.txt"}, {"01.txt", "02.txt"}}
	if err := Apply(dir, plans); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "01.txt"))
	if string(b) != "first" {
		t.Fatalf("01.txt = %q", b)
	}
}

func TestScanSkipsSubfoldersAndHidden(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, ".DS_Store"), nil, 0o644)
	os.Mkdir(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "sub", "b.txt"), nil, 0o644)
	files, err := ScanFiles(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		got = append(got, f.Name)
	}
	sort.Strings(got)
	eq(t, got, []string{"a.txt"})
}
