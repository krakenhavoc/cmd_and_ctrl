package suite

import (
	"context"
	"sort"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/pinned"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// strength_test.go is the fast gate of the strength measurement (#3615,
// docs/bot-testing.md "Strength against the pinned baseline").
//
// testdata/strength holds a hundred-odd positions mined from curated-deck
// decision logs, each a window where one answer is right by a rule a
// player would not argue with (block or die, swing for the kill, never
// remove your own permanent, take the land a search offers). Each
// position's first tag is its area: combat, targeting, mana,
// multiplayer or choice.
//
// Two things fail the build, both in milliseconds:
//   - a GATED position missed by today's heuristic (a small subset, the
//     rules nobody argues with);
//   - today's heuristic passing FEWER positions than the heuristic
//     pinned at pinned.Commit. A change may trade one position for
//     another, but the suite as a whole must not go backwards against
//     the pin.
//
// The full game measurement is `boteval strength`, minutes of wall
// clock, and is not run here.

const strengthDir = "testdata/strength"

var strengthAreas = map[string]bool{"combat": true, "targeting": true, "mana": true, "multiplayer": true, "choice": true}

func TestStrengthSuite(t *testing.T) {
	positions, err := Load(strengthDir)
	if err != nil {
		t.Fatalf("load the strength suite: %v", err)
	}
	if len(positions) < 100 {
		t.Fatalf("the strength suite has %d positions; it is meant to hold at least 100", len(positions))
	}
	gated := 0
	for _, p := range positions {
		if !p.Labelled() {
			t.Errorf("%s: unlabelled; the strength suite holds answered positions only", p.ID)
		}
		if len(p.Tags) == 0 || !strengthAreas[p.Tags[0]] {
			t.Errorf("%s: first tag %v is not an area (combat, targeting, mana, multiplayer, choice)", p.ID, p.Tags)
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
