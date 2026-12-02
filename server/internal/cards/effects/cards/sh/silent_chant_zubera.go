package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Silent-Chant Zubera — Creature — Zubera Spirit {1}{W}, 1/2 (Champions of
// Kamigawa, #5603):
//
//	"When this creature dies, you gain 2 life for each Zubera that died this
//	 turn."
//
// Counted as the trigger resolves from the turn's exits, this creature among
// them, each read as it last existed (CR 603.10a). "Zubera" reads through a
// text change (CR 612.2).
func init() {
	const label = "Silent-Chant Zubera — gain 2 life for each Zubera that died this turn"
	effects.Register(effects.Spec{
		OracleID:     "8d5a8513-0728-46ff-be72-3aefa07c7658",
		Name:         "Silent-Chant Zubera",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies(label, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				n := effects.OldD118CreaturesOfTypeThatDiedThisTurn(g, ctx.TextSubtype("Zubera"))
				return effects.GainLife{Amount: 2 * n}.Apply(ctx)
			}),
		},
	})
}
