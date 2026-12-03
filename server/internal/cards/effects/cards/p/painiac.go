package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Painiac — Creature — Brainiac {2}{R}, 0/3 (Unstable, S82 gap7 batch
// f022):
//
//	"At the beginning of your upkeep, roll a six-sided die. This creature
//	 gets +X/+0 until end of turn, where X is the result."
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "685c1f37-2519-4fe5-908d-27d359cb5ad9",
		Name:         "Painiac",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Painiac — roll a six-sided die; this creature gets +X/+0 until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RollDice{Sides: 6, N: 1, Then: painiacRolled}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

var painiacRolled = effects.CardTail("dice/painiac", func(ctx *effects.Context, o game.TailOutcome) error {
	x := effects.DiceResult(o)
	if len(o.Rolls) == 0 || x <= 0 {
		return nil
	}
	if _, ok := effects.BattlefieldCardForEffect(ctx.Game, ctx.Source()); !ok {
		return nil
	}
	return effects.BoostUntilEOT{Target: ctx.Source(), Power: x, Label: "Painiac — +X/+0 until end of turn"}.Apply(ctx)
})
