package suite

import (
	"context"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// strength_test.go is the fast gate of the strength measurement (#3615,
// docs/bot-testing.md "Strength against the pinned baseline").
//
// testdata/strength holds two hundred-odd positions mined from curated-deck
// decision logs, each a window where one answer is right by a rule a
// player would not argue with (block or die, swing for the kill, never
// remove your own permanent, take the land a search offers). Each
// position's first tag is its area: combat, targeting, mana,
// multiplayer, choice or judged (an expert's call on a sampled window,
// docs/bot-measurements/3615-judged-positions.md).
//
// Two things fail the build, both in milliseconds:
//   - a GATED position missed by today's heuristic (a small subset, the
//     rules nobody argues with);
//   - today's heuristic passing FEWER positions than the heuristic
//     pinned at pinned.Commit. A change may trade one position for
//     another, but the suite as a whole must not go backwards against
//     the pin;
//   - a miss that known-misses.txt and known-misses/ do not list, or
//     a listed position that now passes (#6572). The ledger is the
//     to-do list the area routines pick off; it hides nothing from the
//     pass rate.
//
// The full game measurement is `boteval strength`, minutes of wall
// clock, and is not run here.

const strengthDir = "testdata/strength"

var strengthAreas = map[string]bool{"combat": true, "targeting": true, "mana": true, "multiplayer": true, "choice": true, "judged": true}

// strengthLoad is testdata/strength, read once per test binary. Load is
// strict and slow: over a thousand gzipped boards, about 20 s under
// -race on a CI runner. Thirty tests here each read the whole directory
// to pick out their few positions, so reading it once each pushed the
// package to the 30-minute `go test -timeout` (#7178). Every caller gets
// the same positions Load returns, so a test must not edit one: Run only
// reads them (TestStrengthSuite already hands one slice to two policies),
// and a test that changes a board reads its own copy with LoadFile(p.path),
// as TestFreeAttackSparesATapAbility does.
var strengthLoad struct {
	once      sync.Once
	positions []Position
	err       error
}

// loadStrength returns the strength suite's positions, sorted by id as
// Load returns them, reading the directory on the first call only. The
// slice is a copy, so a caller may filter or reorder it, but the
// positions in it are shared and read-only.
func loadStrength(t *testing.T) []Position {
	t.Helper()
	strengthLoad.once.Do(func() {
		strengthLoad.positions, strengthLoad.err = Load(strengthDir)
	})
	if strengthLoad.err != nil {
		t.Fatalf("load the strength suite: %v", strengthLoad.err)
	}
	return slices.Clone(strengthLoad.positions)
}

func TestStrengthSuite(t *testing.T) {
	positions := loadStrength(t)
	if len(positions) < 100 {
		t.Fatalf("the strength suite has %d positions; it is meant to hold at least 100", len(positions))
	}
	gated := 0
	for _, p := range positions {
		if !p.Labelled() {
			t.Errorf("%s: unlabelled; the strength suite holds answered positions only", p.ID)
		}
		if len(p.Tags) == 0 || !strengthAreas[p.Tags[0]] {
			t.Errorf("%s: first tag %v is not an area (combat, targeting, mana, multiplayer, choice, judged)", p.ID, p.Tags)
		}
		if strings.TrimSpace(p.Note) == "" || p.Source.Reviewer == "" || p.Source.GameID == "" {
			t.Errorf("%s: needs a note (the one-line why), a reviewer and the game it came from", p.ID)
		}
		if p.Gates(gatePolicy) {
			gated++
		}
	}
	if gated == 0 {
		t.Errorf("no position in %s is gated on %q", strengthDir, gatePolicy)
	}

	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	now := Run(ctx, positions, cur, RunOptions{})
	pin := Run(ctx, positions, pinned.New().Policy, RunOptions{})

	for _, f := range now.GateFailures(gatePolicy) {
		t.Errorf("gated strength position failed: %s", f)
	}
	// The ledger of known misses must be exactly today's misses: nothing
	// is hidden from the pass rate, and every miss is accounted for.
	known, err := KnownMisses(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]bool{}
	for _, p := range positions {
		ids[p.ID] = true
	}
	for id := range known {
		if !ids[id] {
			t.Errorf("the known misses list %s, which is not a position in %s", id, strengthDir)
		}
	}
	for _, r := range now.Results {
		_, listed := known[r.ID]
		switch missed := r.Outcome != OutcomeAgree; {
		case missed && !listed:
			t.Errorf("today's heuristic misses %s (chose %q), which is not a known miss: add %s/%s.txt saying why, or fix the miss", r.ID, r.Label, KnownMissesDir, r.ID)
		case !missed && listed:
			t.Errorf("today's heuristic passes %s, a known miss: delete its file in %s or its line in %s", r.ID, KnownMissesDir, KnownMissesFile)
		}
	}
	if now.Agree < pin.Agree {
		t.Errorf("today's heuristic passes %d of %d strength positions, the one pinned at %s passes %d: the change goes backwards against the pin",
			now.Agree, now.Labelled, pinned.Commit, pin.Agree)
	}

	// The report a reader of `go test -v` wants: pass rate by area, and
	// what is missed.
	byArea := map[string][2]int{}
	area := map[string]string{}
	for _, p := range positions {
		area[p.ID] = p.Tags[0]
	}
	var missed []string
	for _, r := range now.Results {
		a := byArea[area[r.ID]]
		a[1]++
		if r.Outcome == OutcomeAgree {
			a[0]++
		} else {
			missed = append(missed, r.ID+" chose "+r.Label)
		}
		byArea[area[r.ID]] = a
	}
	areas := make([]string, 0, len(byArea))
	for a := range byArea {
		areas = append(areas, a)
	}
	sort.Strings(areas)
	for _, a := range areas {
		t.Logf("%-12s %d/%d", a, byArea[a][0], byArea[a][1])
	}
	t.Logf("today %d/%d, pinned %d/%d, %d gated", now.Agree, now.Labelled, pin.Agree, pin.Labelled, gated)
	for _, m := range missed {
		t.Logf("  miss %s", m)
	}
}
