package gamestally

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestTheRepositoryTallyParses reads the tally the repository keeps:
// every file in docs/bot-measurements/games-tally/ must parse, so a
// hand-edited or half-merged line fails CI instead of the next sum, and
// games-tally.md keeps the markers `boteval tally --md` rewrites.
func TestTheRepositoryTallyParses(t *testing.T) {
	dir := FindDir(".")
	if dir == "" {
		t.Fatal("no docs/bot-measurements above the package")
	}
	entries, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	backfills := 0
	for _, e := range entries {
		if e.Tool == "backfill" {
			backfills++
			if !e.Estimate {
				t.Error("the backfill line is not marked as an estimate")
			}
		}
	}
	if backfills != 1 {
		t.Errorf("the tally holds %d backfill lines, want exactly 1", backfills)
	}
	md, err := os.ReadFile(filepath.Join(filepath.Dir(dir), "games-tally.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), MarkBegin) || !strings.Contains(string(md), MarkEnd) {
		t.Error("games-tally.md lost the markers `boteval tally --md` rewrites")
	}
	t.Log(Sum(entries).Text())
}
