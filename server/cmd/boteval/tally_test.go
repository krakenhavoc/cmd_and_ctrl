package main

import (
	"io"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/botarena"
)

// TestArenaTallyLine is #8662's arena line: the games played, the seats
// and the table's kind, with --no-tally and --tally-dir parsed.
func TestArenaTallyLine(t *testing.T) {
	a, err := parseArenaFlags([]string{"--seats", "heuristic,heuristic,heuristic,heuristic", "--games", "8", "--pressure", "--no-tally", "--tally-dir", "/tmp/x"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !a.tally.skip || a.tally.dir != "/tmp/x" {
		t.Errorf("tally flags %+v", a.tally)
	}
	e := a.tallyEntry(7)
	if e.Tool != "arena-pressure" || e.Games != 7 || e.Seats != 4 || e.Table != "commander" || e.Estimate {
		t.Errorf("entry %+v", e)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--seats", "heuristic,heuristic,heuristic,heuristic", "--two-headed-giant"}, "two-headed-giant"},
		{[]string{"--seats", "heuristic,heuristic,heuristic,heuristic", "--format", "oathbreaker"}, "oathbreaker"},
		{[]string{"--seats", "heuristic,heuristic"}, "commander"},
	} {
		a, err := parseArenaFlags(c.args, io.Discard)
		if err != nil {
			t.Fatalf("%v: %v", c.args, err)
		}
		if got := a.tableKind(); got != c.want {
			t.Errorf("%v: table kind %q, want %q", c.args, got, c.want)
		}
		if a.tally.skip {
			t.Errorf("%v: the tally is on by default", c.args)
		}
	}
}

// TestStrengthTallyLines splits a strength run's games by table size.
func TestStrengthTallyLines(t *testing.T) {
	o, err := parseStrength([]string{"--tables", "a,b,c,d;e,f", "--no-tally"}, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if !o.tally.skip {
		t.Error("--no-tally not parsed")
	}
	rep := botarena.StrengthReport{Games: []botarena.StrengthGame{{Table: 0}, {Table: 0}, {Table: 1}, {Table: 0}}}
	got := strengthTallyEntries(o, rep)
	if len(got) != 2 || got[0].Seats != 2 || got[0].Games != 1 || got[1].Seats != 4 || got[1].Games != 3 {
		t.Fatalf("entries %+v", got)
	}
	if got[0].Tool != "strength" || got[0].Table != "a,b,c,d;e,f" {
		t.Errorf("entry %+v", got[0])
	}
}
