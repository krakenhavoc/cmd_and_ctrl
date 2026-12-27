package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Price of Glory — Enchantment {2}{R} (Secret Lair Drop):
//
//	"Whenever a player taps a land for mana, if it's not that player's turn, destroy
//	 that land."
//
// Manabarbs' watch on EventManaAbilityActivated (a land now tapped for mana, by hand or
// the auto-tapper), with an intervening "if" (CR 603.4): the trigger exists only when
// the turn is not the tapping player's, and the condition is read again as it
// resolves. The land is the one tapped, named by the event as the object it was (a
// land that has left or come back is not destroyed, CR 400.7). Every player's lands, the
// enchantment's controller's included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "35064a72-c052-496f-8f1a-6dbc5e617d3f",
		Name:         "Price of Glory",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventManaAbilityActivated},
			AppliesTo: func(ev game.Event, _ *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B20LandTappedForMana(ev, g) && priceOfGloryNotTheirTurn(g, ev.Actor)
			},
			Key: "Price of Glory — destroy that land",
			// tap55 (#8386, #8387): the auto-tapper ranks this tap as it costs.
			TapToll: game.TapToll{Loss: true, OffTurnOnly: true},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ev := item.Trigger.Event
				if !priceOfGloryNotTheirTurn(g, ev.Actor) {
					return nil
				}
				return effects.DestroyTarget{Target: ev.CardID}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// priceOfGloryNotTheirTurn is the intervening "if it's not that player's
// turn". Under shared team turns it is each active player's turn (CR 805.4a).
func priceOfGloryNotTheirTurn(g *game.Game, player uuid.UUID) bool {
	return player != uuid.Nil && !effects.IsYourTurn(g, player)
}
