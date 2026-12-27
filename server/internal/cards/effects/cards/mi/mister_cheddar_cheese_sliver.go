package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mister Cheddar, Cheese Sliver — Legendary Creature — Rat Sliver {4}{B},
// 5/5 (Unknown Event playtest, S82 S9-20, #6479):
//
//	"Rats and Slivers you control are Rat Slivers in addition to their
//	 other types and have ratmanship. (They can't be blocked except by
//	 Cats, Rats, or other creatures with ratmanship.)
//	 As long as Mister Cheddar is your commander, Sliver cards in your deck
//	 have "Your deck may contain any number of this card.""
//
// A layer-4 static adds both types to every Rat or Sliver permanent you
// control, and a layer-6 grant gives every Rat or Sliver you control
// ratmanship, reading the types after layer 4 (CR 613.1d, 613.1f).
// Ratmanship's block rule is the engine's (game.KeywordRatmanship). The
// deck rule is the deck checker's (internal/deck/commander_deck_rules.go).
func init() {
	ratOrSliver := func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller &&
			(target.HasSubtype(source.TextSubtype("Rat")) || target.HasSubtype(source.TextSubtype("Sliver")))
	}
	grant := effects.KeywordGrant(ratOrSliver, game.KeywordRatmanship)
	grant.Label = "Rats and Slivers you control have ratmanship."
	effects.Register(effects.Spec{
		OracleID:     "89986b4b-3ee0-4bfb-9fc2-38ba20fed129",
		Name:         "Mister Cheddar, Cheese Sliver",
		Completeness: effects.CompletenessFull,
		Static: effects.OnePrintedEffect("Rats and Slivers you control are Rat Slivers in addition to their other types and have ratmanship.", game.StaticAbility{
			Label:     "Rats and Slivers you control are Rat Slivers in addition to their other types.",
			Layer:     game.Layer4Type,
			AppliesTo: ratOrSliver,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
				for _, t := range source.TextSubtypes("Rat", "Sliver") {
					if !effects.HasFold(c.Subtypes, t) {
						c.Subtypes = append(c.Subtypes, t)
					}
				}
			},
		}, grant),
	})
}
