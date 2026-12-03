package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Diviner of Fates — Creature — Octopus Wizard {W}{U}{B}, 2/3 (Alchemy:
// Streets of New Capenna, S82 GAP7 batch f111, #6479):
//
//	"When this creature enters, it connives.
//	 Whenever you discard one or more cards, seek a card that shares a card
//	 type with one of the discarded cards. This ability triggers only once
//	 each turn."
//
// One trigger per batch of discards (CR 603.2c) — the connive discard is
// one — spent for the turn when it goes on the stack. The seek (seek.go,
// seam S7-03) takes one card at random that shares at least one card type
// with any card discarded in that batch.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "959f3a28-72fc-450f-8874-0f0c15020ad7",
		Name:         "Diviner of Fates",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersItConnives("Diviner of Fates — it connives"),
			effects.TriggersOnlyOnceEachTurn(effects.OncePerBatch(effects.On(game.EventDiscardCard, effects.S82F111YouDiscarded,
				"Diviner of Fates — seek a card that shares a card type with one of the discarded cards",
				func(g *game.Game, item *game.StackItem) error {
					types := effects.S82F111DiscardedTypes(g, item)
					if len(types) == 0 {
						return nil
					}
					return effects.Seek{N: 1, Match: effects.CardSharesATypeWithAny(types)}.Apply(effects.NewContext(g, item))
				}))),
		},
	})
}
