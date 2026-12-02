package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Balshan Beguiler — Creature — Human Wizard {2}{U}, 1/1 (Odyssey, S82 gap batch
// d010, #5613):
//
//	"Whenever this creature deals combat damage to a player, that player reveals
//	 the top two cards of their library. You choose one of those cards and put
//	 it into their graveyard."
//
// Both cards are revealed; the Beguiler's controller picks one, which goes to
// the graveyard, and the other stays on top. A library of one card gives that
// card up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "928a7fbc-ba34-42a9-947e-0f3bf1cba152",
		Name:         "Balshan Beguiler",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Balshan Beguiler — that player reveals the top two cards of their library; you put one into their graveyard",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.OldD010BuryTopCards(ctx, ctx.Trigger().Event.Target, 2, 1, "Balshan Beguiler", false)
				}),
		},
	})
}
