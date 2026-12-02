package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ragamuffyn — Creature — Zombie Cleric {2}{B}, 2/2 (Dissension, S82 gap batch
// d074, #5598):
//
//	"Hellbent — {T}, Sacrifice a creature or land: Draw a card. Activate only
//	 if you have no cards in hand."
//
// Keldon Megaliths's hellbent gate (NoCardsInHand), read as the ability is
// activated, on a cost that taps the Ragamuffyn and sacrifices a creature or a
// land, itself included. It needs no summoning-sickness exception: the tap is
// the creature's own (CR 302.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "20d09deb-6b78-4aa9-93c2-81385e0091a9",
		Name:         "Ragamuffyn",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "Hellbent — {T}, Sacrifice a creature or land: Draw a card. Activate only if you have no cards in hand.",
			Purpose:   game.Purpose{Answers: game.AnswerSacOutlet, Draws: 1},
			Cost:      effects.Plus(effects.TapCost(), effects.SacrificeN(1, "a creature or land", effects.Or(effects.Creature(), effects.Land()))),
			Condition: effects.NoCardsInHand(),
			Effect:    effects.DrawOneCardEffect,
		}},
	})
}
