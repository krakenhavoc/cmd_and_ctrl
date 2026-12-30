package suite

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestDVanaTendiDoesNotUntapAnOpponents6699 pins judged-68f374fa-1524-s3,
// a wasted target of the same kind as #6699's destroy at Purphoros: in its
// own upkeep, with nothing of its own tapped, the bot spent D'Vana Tendi's
// "{T}: Untap another target permanent." on heuristic2's tapped Lotus
// Cobra. The clause declared nothing, so the opposing pick was priced as
// removal (+3.31), and the untap handed the defender a blocker and took
// Tendi out of the attack.
//
// The catalog now declares that clause Beneficial, as Kiora's Follower's
// identical row already was (#6715). The frozen view predates the
// declaration, so it is stamped on here as a live view sends it
// (legal_targets.beneficial); the position file is left alone. With it
// the bot passes. With Config.PriceBeneficialRows off, the Cobra is
// priced as removal again.
func TestDVanaTendiDoesNotUntapAnOpponents6699(t *testing.T) {
	pos := loadIDs(t, "judged-68f374fa-1524-s3")
	if len(pos) != 1 {
		t.Fatalf("found %d positions", len(pos))
	}
	frozen := pos[0]
	if r := Run(context.Background(), []Position{frozen}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("the frozen view, without the declaration, agrees already (%q); the stamp is not what fixes it", r.Label)
	}
	stamped := stampBattlefield(t, frozen, 1, func(c *protocol.CardView) bool {
		if c.Name != "D'Vana Tendi, Optimistic Ensign" {
			return false
		}
		c.ActivatedAbilities = append([]protocol.ActivatedAbilityView(nil), c.ActivatedAbilities...)
		row := &c.ActivatedAbilities[0]
		if row.LegalTargets == nil {
			t.Fatalf("D'Vana Tendi's untap row carries no legal_targets")
		}
		lt := *row.LegalTargets
		lt.Beneficial = true
		row.LegalTargets = &lt
		return true
	})
	if r := Run(context.Background(), []Position{stamped}, heuristic.New(), RunOptions{}).Results[0]; r.Outcome != OutcomeAgree {
		t.Errorf("with the clause declared Beneficial the heuristic chose %q (%s), want a pass", r.Label, r.Reason)
	}
	off := heuristic.DefaultConfig()
	off.PriceBeneficialRows = false
	if r := Run(context.Background(), []Position{stamped}, heuristic.NewWithConfig(off), RunOptions{}).Results[0]; r.Outcome == OutcomeAgree {
		t.Errorf("agrees with PriceBeneficialRows off too; the switch is not what fixes it")
	}
}
