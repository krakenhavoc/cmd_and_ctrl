package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Otarian Juggernaut — Artifact Creature — Juggernaut {4}, 2/3 (Odyssey, S82 gap
// batch d018, #5613):
//
//	"This creature can't be blocked by Walls.
//	 Threshold — As long as there are seven or more cards in your graveyard, this
//	 creature gets +3/+0 and attacks each combat if able."
//
// Juggernaut's block rule, then two statics gated on the controller's
// graveyard read live (Anurid Barkripper's threshold pump, and the attack
// requirement of AttacksEachCombatWhere scoped to this creature while the
// threshold holds).
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c19f79bb-a608-4455-98ef-aac129cea8c5",
		Name:         "Otarian Juggernaut",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.FraThresholdSelfPT(3, 0),
			func() game.StaticAbility {
				s := effects.AttacksEachCombatWhere(func(target *game.Card, g *game.Game, source *game.Card) bool {
					return effects.SelfOnly(target, g, source) && effects.FraThresholdMet(g, source.Controller)
				})
				s.Label = "Threshold — attacks each combat if able while there are seven or more cards in your graveyard."
				return s
			}(),
		},
		BlockRules: []game.BlockRule{
			effects.CantBeBlockedBy(effects.OnSelf(), effects.Subtype("Wall"), "Walls"),
		},
	})
}
