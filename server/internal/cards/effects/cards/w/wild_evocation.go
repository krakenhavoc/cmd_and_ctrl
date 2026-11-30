package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Wild Evocation — Enchantment {5}{R} (Magic 2011, S82, #5579):
//
//	"At the beginning of each player's upkeep, that player reveals a card at
//	 random from their hand. If it's a land card, the player puts it onto the
//	 battlefield. Otherwise, the player casts it without paying its mana cost
//	 if able."
//
// The random reveal is OldB639RevealRandomFromHand; the rest is
// LandOntoBattlefieldOrMustCastFree: a land is put onto the battlefield, any
// other card is cast from the hand during the resolution (CR 608.2g), with no
// decline while a legal cast exists. A card that can't be cast stays in hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9cf1af53-ab9f-4cce-bdb5-2c13b805523d",
		Name:         "Wild Evocation",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtEachUpkeep("Wild Evocation — that player reveals a card at random from their hand; a land enters, anything else is cast if able",
				func(g *game.Game, item *game.StackItem) error {
					if item.Trigger == nil {
						return nil
					}
					player := item.Trigger.Event.Actor
					if p := g.PlayerByIDForEffect(player); p == nil || p.Eliminated {
						return nil
					}
					ctx := effects.NewContext(g, item)
					id, ok := effects.OldB639RevealRandomFromHand(ctx, player, "Wild Evocation — revealed at random")
					if !ok {
						return nil
					}
					return effects.LandOntoBattlefieldOrMustCastFree(g, player, item.SourceCardID, "Wild Evocation", id)
				}),
		},
	})
}
