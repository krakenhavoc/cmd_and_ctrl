package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// issue6795Positions are #6795's open-seat windows from #3615's round 11
// combat pass, re-captured on develop: Danitha (w018), Charming Scoundrel
// (w032), Rabbit Battery (w113) and Memnite (w071), each with a seat that
// has nothing able to block it, each passed as "nothing worth doing".
var issue6795Positions = map[string]bool{
	"judged-53b1b4e2-576-s1": true,
	"judged-70b2916e-642-s1": true,
	"judged-75be546e-266-s1": true,
	"judged-96b6fd65-383-s0": true,
}

func loadIssue6795(t *testing.T) []Position {
	t.Helper()
	all := loadStrength(t)
	var positions []Position
	for _, p := range all {
		if issue6795Positions[p.ID] {
			positions = append(positions, p)
		}
	}
	if len(positions) != len(issue6795Positions) {
		t.Fatalf("found %d of the %d #6795 positions in %s", len(positions), len(issue6795Positions), strengthDir)
	}
	return positions
}

// issue8030Passes are #6795 windows today's heuristic passes on purpose.
// Danitha's 2 at a seat far behind was worth +0.02 at threatDamageScale's
// old 0.5 floor; the owner widened the floor to 0.25 on #8030 so the table
// sends less damage at a seat that has fallen behind, and the attack now
// prices under holding Wild Slash. It is a known miss, not a regression.
var issue8030Passes = map[string]bool{
	"judged-53b1b4e2-576-s1": true,
}

// TestFreeDamageAtAnOpenSeatIsSent pins #6795 (Config.AttackOpenFree):
// each attack is priced above zero and under PassThreshold, so it is sent
// with the switch and passed without it, except issue8030Passes, which
// today's heuristic passes.
func TestFreeDamageAtAnOpenSeatIsSent(t *testing.T) {
	positions := loadIssue6795(t)
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, r := range Run(ctx, positions, cur, RunOptions{}).Results {
		if issue8030Passes[r.ID] {
			if r.Outcome == OutcomeAgree {
				t.Errorf("%s: today's heuristic sent the attack; #8030's threat floor should price it under the pass", r.ID)
			}
			continue
		}
		if r.Outcome != OutcomeAgree {
			t.Errorf("%s: today's heuristic chose %q; the attack at the open seat is the move", r.ID, r.Label)
		}
	}
	cfg := heuristic.DefaultConfig()
	cfg.AttackOpenFree = false
	for _, r := range Run(ctx, positions, heuristic.NewWithConfig(cfg), RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: with AttackOpenFree off the attack is still sent; the switch is not what fixes it", r.ID)
		}
	}
}

// TestFreeAttackSparesATapAbility: Memnite with a {T} ability is not sent
// under the bar, because the attack price does not see what tapping it
// gives up.
func TestFreeAttackSparesATapAbility(t *testing.T) {
	// The board is edited below, so it is read into a copy of its own:
	// loadStrength's positions are shared by every test in the binary.
	var memnite []Position
	for _, p := range loadIssue6795(t) {
		if p.ID == "judged-96b6fd65-383-s0" {
			own, err := LoadFile(p.path)
			if err != nil {
				t.Fatal(err)
			}
			memnite = append(memnite, own)
		}
	}
	v := &memnite[0].Input.View
	found := false
	for i := range v.Battlefield.Cards {
		c := &v.Battlefield.Cards[i]
		if c.Name == "Memnite" {
			c.ActivatedAbilities = append(c.ActivatedAbilities, protocol.ActivatedAbilityView{Ref: "test:tap", TapCost: true})
			found = true
		}
	}
	if !found {
		t.Fatal("no Memnite on the battlefield")
	}
	cur, err := tiers.New(tiers.Heuristic, tiers.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range Run(context.Background(), memnite, cur, RunOptions{}).Results {
		if r.Outcome == OutcomeAgree {
			t.Errorf("%s: a Memnite with a {T} ability was sent under the bar (%q)", r.ID, r.Label)
		}
	}
}
