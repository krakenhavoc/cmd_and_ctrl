package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ink Dissolver — Creature — Merfolk Wizard {1}{U}, 2/1 (Morningtide, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card of
//	 your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, each opponent mills three cards."
//
// Kinship is OldD058Kinship; the mill is Ruin Crab's, three per opponent through
// the mill primitive.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a138ca33-6ea4-468e-9cfb-c908ee62c516",
		Name:         "Ink Dissolver",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OldD058Kinship("Ink Dissolver", "may/old-d058-ink-dissolver-reveal", func(ctx *effects.Context) error {
				return effects.MillEachPlayerInTurn(ctx, ctx.Opponents(), effects.ConstantMill(3), game.KeyedTail{})
			}),
		},
	})
}
