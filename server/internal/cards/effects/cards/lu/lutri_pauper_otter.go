package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lutri, Pauper Otter — Legendary Creature — Elemental Otter
// {3}{U/R}{U/R}, 3/4 (Mystery Booster 2 playtest):
//
//	"Companion — Your starting deck contains no cards with a silver, gold,
//	 orange, or purple expansion symbol. (If this card is your chosen
//	 companion, you may put it into your hand from outside the game for {3}
//	 as a sorcery.)
//	 When Lutri, Pauper Otter enters the battlefield, discard your hand,
//	 then draw three cards."
//
// The companion condition is the deck check's (internal/deck,
// companion_lutri_pauper_otter.go: every starting-deck printing is a
// common); the {3} special action is the companion seam every companion
// uses (ADR 0172). The enters trigger is Bedlam Reveler's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ffb6e274-dc19-4280-8dcd-020c5920ede2",
		Name:         "Lutri, Pauper Otter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Lutri, Pauper Otter — discard your hand, then draw three cards", effects.Do(
				effects.Instruction(func(ctx *effects.Context) error {
					_, err := effects.DiscardWholeHand(ctx.Game, ctx.Controller())
					return err
				}),
				effects.DrawCards{N: 3},
			)),
		},
	})
}
