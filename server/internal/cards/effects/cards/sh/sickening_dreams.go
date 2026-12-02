package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sickening Dreams — Sorcery {1}{B} (Torment, #5612):
//
//	"As an additional cost to cast this spell, discard X cards.
//	 Sickening Dreams deals X damage to each creature and each player."
//
// DiscardXCost: the X announced with the cast is the number of cards
// discarded (CR 601.2f). The damage is one event to every creature and every
// player (CR 120.2); at X = 0 it does nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "728d2e30-2f36-4054-81db-29b01e376a82",
		Name:           "Sickening Dreams",
		Completeness:   effects.CompletenessFull,
		XMatters:       true,
		AdditionalCost: effects.DiscardXCost(),
		Purpose:        game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, AmountIsX: true}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := ctx.X()
			if x <= 0 {
				return nil
			}
			return effects.B23DamageEachCreatureAndEachPlayer(ctx, x)
		},
	})
}
