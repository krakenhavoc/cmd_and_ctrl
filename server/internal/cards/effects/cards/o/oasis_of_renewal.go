package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Oasis of Renewal — Legendary Enchantment {B}{G}{U} (Alchemy: Tarkir:
// Dragonstorm, S82 GAP7 batch f112, #6479):
//
//	"When Oasis of Renewal enters and whenever a land card leaves your
//	 graveyard, seek a land card. This ability triggers only once each turn.
//	 When Oasis of Renewal enters and whenever a nonland card leaves your
//	 graveyard, seek a nonland card. This ability triggers only once each
//	 turn."
//
// Two abilities, each its own once-each-turn tally (CR 400.7 per object).
// A card leaves a graveyard by any move out of it, a cast included; its
// card type is read as it was in the graveyard (a token is no card).
//
// No simplification.
func init() {
	watches := append([]game.EventKind{game.EventETB}, effects.LeftGraveyardEvents...)
	ability := func(land bool, label string) game.TriggeredAbility {
		return effects.TriggersOnlyOnceEachTurn(effects.WithOwnEntry(effects.OnAny(watches,
			func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
				if effects.Self(ev, source, lki, g) {
					return true
				}
				c, ok := effects.CardThatLeftYourGraveyard(ev, source, g)
				return ok && effects.WasCardInAGraveyard(c, func(x game.Card) bool { return x.IsLand() == land })
			}, label, effects.Do(effects.Seek{N: 1, Match: effects.S82F112LandOrNonland(land)}))))
	}
	effects.Register(effects.Spec{
		OracleID:     "934b3918-2105-46a7-a8d8-5c4d880d67fd",
		Name:         "Oasis of Renewal",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2},
		Triggered: []game.TriggeredAbility{
			effects.GraveyardMovesOnly(ability(true, "Oasis of Renewal — seek a land card")),
			effects.GraveyardMovesOnly(ability(false, "Oasis of Renewal — seek a nonland card")),
		},
	})
}
