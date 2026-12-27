package gamestally

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var day = time.Date(2026, 12, 27, 6, 30, 0, 0, time.UTC)

func TestAppendWritesOneFilePerRunAndReadSumsThem(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "games-tally")
	a := Entry{Date: day, Tool: "arena", Rev: "feat/x@abc", Table: "commander", Seats: 4, Games: 24, Note: "heuristic heuristic, heuristic-pinned"}
	b := Entry{Date: day, Tool: "strength", Rev: "develop@def", Table: "curated", Seats: 4, Games: 48}
	p1, err := Append(dir, a)
	if err != nil {
		t.Fatal(err)
	}
	// The same run, the same second: a second file, never the first
	// one appended to or overwritten, so two branches never touch one
	// file.
	p2, err := Append(dir, b, Entry{Date: day, Tool: "strength", Table: "curated", Seats: 2, Games: 8})
	if err != nil {
		t.Fatal(err)
	}
	if p1 == p2 {
		t.Fatalf("two runs wrote one file %s", p1)
	}
	for _, p := range []string{p1, p2} {
		if filepath.Dir(p) != dir || !strings.HasPrefix(filepath.Base(p), "20261227T063000Z-") || filepath.Ext(p) != ".csv" {
			t.Errorf("file name %s", p)
		}
	}
	got, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("read %d entries, want 3: %+v", len(got), got)
	}
	var found bool
	for _, e := range got {
		if e.Tool == "arena" {
			found = true
			if e != a {
				t.Errorf("round trip: got %+v, want %+v", e, a)
			}
		}
	}
	if !found {
		t.Error("the arena line was not read back")
	}
	s := Sum(got)
	if s.Games != 80 || s.Measured != 80 || s.Estimated != 0 || s.Runs != 3 {
		t.Errorf("sum %+v", s)
	}
	if s.ByTool["strength"] != 56 || s.ByTool["arena"] != 24 {
		t.Errorf("by tool %v", s.ByTool)
	}
	if tools := s.Tools(); strings.Join(tools, ",") != "strength,arena" {
		t.Errorf("tools order %v", tools)
	}
}

func TestSumKeepsTheEstimateApart(t *testing.T) {
	s := Sum([]Entry{
		{Date: day, Tool: "backfill", Games: 57000, Estimate: true},
		{Date: day.AddDate(0, 0, 1), Tool: "arena", Games: 16},
	})
	if s.Games != 57016 || s.Estimated != 57000 || s.Measured != 16 || s.Runs != 1 {
		t.Errorf("sum %+v", s)
	}
	if !s.First.Equal(day) || !s.Last.Equal(day.AddDate(0, 0, 1)) {
		t.Errorf("first %v last %v", s.First, s.Last)
	}
	if !strings.HasPrefix(s.Text(), "games played: 57,016 (16 measured in 1 runs, 57,000 estimated)") {
		t.Errorf("text %q", s.Text())
	}
}

func TestReadRefusesAMalformedFile(t *testing.T) {
	for name, body := range map[string]string{
		"header": "when,tool\n2026-12-27,arena\n",
		"games":  strings.Join(Header, ",") + "\n2026-12-27,arena,x,commander,4,many,0,\n",
		"date":   strings.Join(Header, ",") + "\nyesterday,arena,x,commander,4,4,0,\n",
		"flag":   strings.Join(Header, ",") + "\n2026-12-27,arena,x,commander,4,4,yes,\n",
		"fields": strings.Join(Header, ",") + "\n2026-12-27,arena,x\n",
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "bad.csv"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(dir); err == nil || !strings.Contains(err.Error(), "bad.csv") {
			t.Errorf("%s: err %v, want one naming bad.csv", name, err)
		}
	}
}

func TestReadOfAMissingDirIsEmpty(t *testing.T) {
	got, err := Read(filepath.Join(t.TempDir(), "none"))
	if err != nil || len(got) != 0 {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestAppendRefusesBadEntries(t *testing.T) {
	dir := t.TempDir()
	for _, e := range []Entry{
		{Date: day, Tool: "", Games: 1},
		{Date: day, Tool: "a/b", Games: 1},
		{Date: day, Tool: "arena", Games: -1},
	} {
		if _, err := Append(dir, e); err == nil {
			t.Errorf("%+v appended", e)
		}
	}
	if _, err := Append(dir); err == nil {
		t.Error("an empty append was accepted")
	}
}

func TestRecordSkipsAndDrops(t *testing.T) {
	dir := t.TempDir()
	run := Entry{Date: day, Tool: "arena", Seats: 4, Games: 4}

	if p, why, err := Record(dir, true, run); p != "" || err != nil || !strings.Contains(why, "--no-tally") {
		t.Errorf("--no-tally: %q %q %v", p, why, err)
	}
	t.Setenv(EnvSwitch, "OFF")
	if p, why, err := Record(dir, false, run); p != "" || err != nil || !strings.Contains(why, EnvSwitch) {
		t.Errorf("env off: %q %q %v", p, why, err)
	}
	t.Setenv(EnvSwitch, "")
	if p, why, _ := Record(dir, false, Entry{Date: day, Tool: "arena", Games: 0}); p != "" || why != "no games played" {
		t.Errorf("zero games: %q %q", p, why)
	}
	// A test that names no dir never writes into the repository.
	if p, why, _ := Record("", false, run); p != "" || !strings.Contains(why, "test") {
		t.Errorf("no dir in a test: %q %q", p, why)
	}
	p, _, err := Record(dir, false, run, Entry{Date: day, Tool: "arena", Games: 0})
	if err != nil || p == "" {
		t.Fatalf("record: %q %v", p, err)
	}
	got, err := Read(dir)
	if err != nil || len(got) != 1 || got[0].Games != 4 {
		t.Errorf("recorded %+v, %v; want the one line with games", got, err)
	}
}

func TestFindDirWalksUpToTheRepo(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "docs", "bot-measurements"), 0o755); err != nil {
		t.Fatal(err)
	}
	deep := filepath.Join(root, "server", "cmd", "boteval")
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if got, want := FindDir(deep), filepath.Join(root, "docs", "bot-measurements", "games-tally"); got != want {
		t.Errorf("FindDir = %q, want %q", got, want)
	}
	if got := FindDir(t.TempDir()); got != "" {
		t.Errorf("outside a repo FindDir = %q", got)
	}
}

func TestRewriteMarkdownReplacesOnlyTheBlock(t *testing.T) {
	md := "# Tally\n\nbefore\n\n" + MarkBegin + "\nold total\n" + MarkEnd + "\n\nafter\n"
	out, err := RewriteMarkdown(md, Sum([]Entry{{Date: day, Tool: "backfill", Games: 1200, Estimate: true}, {Date: day, Tool: "arena", Games: 34}}), day)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"before", "after", "**1,234 games** as of 2026-12-27", "| backfill | 1,200 |", "| arena | 34 |"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(out, "old total") {
		t.Error("the old block was kept")
	}
	if _, err := RewriteMarkdown("no markers", Totals{}, day); err == nil {
		t.Error("a page with no markers was rewritten")
	}
}

func TestThousands(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 57689: "57,689", 1234567: "1,234,567", -4200: "-4,200"} {
		if got := Thousands(n); got != want {
			t.Errorf("Thousands(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestLargestGameCount(t *testing.T) {
	for _, c := range []struct {
		text string
		want int
	}{
		{"I played 240 all-heuristic four-seat Commander games on develop.", 240},
		{"over 1,152 games, 0 stalls", 1152},
		{"An earlier 48-game run, 24 wins each.", 48},
		{"| strength | 29 / 48, 60.4% (46.3–73.0%), Elo +73 |", 48},
		{"The switches won 144 of 288, 50.0% (95% CI 48.1–51.9).", 288},
		// Not game counts: a seed's name, rounds, decisions, the suite.
		{"the 1000 game goes from a pin win to a draw", 0},
		{"games lasted 7 to 17 rounds and Oathbreaker games ran long", 0},
		{"Seat 2 passed in 112/5391 (2.1%) of its windows; 20 of 971 (2.1%) holds", 0},
		{"| strength suite | 2755 / 2951, 93.4% |", 0},
		{"seed 3 in their games", 0},
		{"24 games here, 96 games there, 12 games again", 96},
	} {
		if got, _ := LargestGameCount(c.text); got != c.want {
			t.Errorf("LargestGameCount(%q) = %d, want %d", c.text, got, c.want)
		}
	}
}

func TestBackfillReadsEachWriteUpOnce(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"README.md":        "One file per measured change, 9999 games.",
		"moved.md":         "1000 games moved.",
		"games-tally.md":   "**57,689 games** as of today.",
		"8000-a.md":        "24 games, then 48 games.",
		"8001-b.md":        "No games here.",
		"8002-c.md":        "The 96-game head to head.",
		"not-markdown.md~": "500 games",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Backfill(dir)
	if err != nil {
		t.Fatal(err)
	}
	sum := 0
	var names []string
	for _, c := range got {
		sum += c.Games
		names = append(names, c.File)
	}
	if strings.Join(names, ",") != "8000-a.md,8001-b.md,8002-c.md" || sum != 144 {
		t.Errorf("backfill %v, sum %d; want the three write-ups and 48+0+96", got, sum)
	}
}
