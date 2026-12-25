package suite

import (
	"context"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestDeclaredAttackRowsCountTowardTheAttack pins the two windows #7638
// had left: Grumgully 4/4 attacks a seat for Bitter Work's card, and
// Giggling Skitterspike attacks for its ping. Both windows predate the
// rows' declarations, so their frozen views were given what the catalog
// declares today; the test sets it too.
func TestDeclaredAttackRowsCountTowardTheAttack(t *testing.T) {
	for _, c := range []struct {
		id, card string
		pp       protocol.PurposeView
		off      func(*heuristic.Config)
	}{
		{"judged-bbcc57bb-1518-s3", "Bitter Work",
			protocol.PurposeView{Fires: "you_attack_player", AttackerMinPower: 4, Draws: 1},
			func(c *heuristic.Config) { c.AttackRowConditions = false }},
		{"judged-858221b7-1418-s3", "Giggling Skitterspike",
			protocol.PurposeView{Fires: "self_attacks", DamageEachOpponentPower: true},
			func(c *heuristic.Config) { c.AttackCountedDamage = false }},
	} {
		ps := loadIDs(t, c.id)
		// loadStrength is shared: change copies only.
		cards := slices.Clone(ps[0].Input.View.Battlefield.Cards)
		ps[0].Input.View.Battlefield.Cards = cards
		stamped := false
		for i := range cards {
			if cards[i].Name != c.card {
				continue
			}
			rows := slices.Clone(cards[i].AbilityRows)
			for ri := range rows {
				if rows[ri].Kind == "triggered" {
					rows[ri].Purpose, stamped = &c.pp, true
				}
			}
			cards[i].AbilityRows = rows
		}
		if !stamped {
			t.Fatalf("%s: no triggered row on %s", c.id, c.card)
		}
		for _, on := range []bool{true, false} {
			cfg := heuristic.DefaultConfig()
			if !on {
				c.off(&cfg)
			}
			r := Run(context.Background(), ps, heuristic.NewWithConfig(cfg), RunOptions{}).Results[0]
			t.Logf("%s: switch %v: %q (%s)", c.id, on, r.Label, r.Reason)
			if (r.Outcome == OutcomeAgree) != on {
				t.Errorf("%s: switch %v: chose %q", c.id, on, r.Label)
			}
		}
	}
}
