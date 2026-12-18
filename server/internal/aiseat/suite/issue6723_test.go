package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
)

// TestProtectionOpensTheKill pins #6723's Mother of Runes window
// (Config.ProtectionEvasion): protection from green makes Adeline
// unblockable at the all-green seat she has dealt 8 commander damage to,
// and her Humans grow her to lethal. Answered as judged with the switch,
// missed without it.
func TestProtectionOpensTheKill(t *testing.T) {
	positions := loadIDs(t, "judged-8807cd3a-1321-s2")
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.ProtectionEvasion = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with ProtectionEvasion off it still agrees; the switch is not what fixes it", r.ID)
		}
	}
}

// TestEdgarsAttackCountsInTheAllIn pins #6723's Edgar Markov window: his
// attack trigger's +1/+1 counter on each Vampire (declared as a
// self-attack team pump for Vampires) makes the all-in at the tapped-out
// seat on 28 lethal.
func TestEdgarsAttackCountsInTheAllIn(t *testing.T) {
	positions := loadIDs(t, "judged-2470760f-1356-s2")
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range Run(context.Background(), positions, cur, RunOptions{}).Results {
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q", r.ID, r.Label)
		}
	}
}

// loadIDs is the strength positions with these ids, all of them.
func loadIDs(t *testing.T, ids ...string) []Position {
	t.Helper()
	all, err := Load(strengthDir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []Position
	for _, p := range all {
		if want[p.ID] {
			out = append(out, p)
		}
	}
	if len(out) != len(ids) {
		t.Fatalf("found %d of the %d positions %v in %s", len(out), len(ids), ids, strengthDir)
	}
	return out
}
