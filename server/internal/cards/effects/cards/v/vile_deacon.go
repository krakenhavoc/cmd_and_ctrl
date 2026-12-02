package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vile Deacon — Creature — Human Cleric {2}{B}{B}, 2/2 (Legions, #5609):
//
//	"Whenever this creature attacks, it gets +X/+X until end of turn, where X
//	 is the number of Clerics on the battlefield."
//
// Bag End Porter's attack pump. X is counted as the ability resolves
// (CR 608.2c) over every Cleric creature on the battlefield, any controller,
// the Deacon itself included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "123147b4-57d0-44cd-bdd5-a449ac86c1cb",
		Name:         "Vile Deacon",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Vile Deacon — it gets +X/+X until end of turn, where X is the number of Clerics on the battlefield",
				func(g *game.Game, item *game.StackItem) error {
					x := effects.OldD037CreaturesOfTypeOnBattlefield(g, item.SourceCardID, "Cleric")
					if x <= 0 || !effects.OnBattlefield(g, item.SourceCardID) {
						return nil
					}
					return effects.BoostUntilEOT{Target: item.SourceCardID, Power: x, Toughness: x,
						Label: "Vile Deacon — +X/+X until end of turn"}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
