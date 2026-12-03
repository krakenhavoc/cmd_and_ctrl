package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Paradox Kraken — Creature — Kraken {4}{U}{U}, 7/7 (Alchemy):
//
//	"When this card is put into your graveyard from anywhere, conjure a
//	 card named Kraken Hatchling into your hand.
//	 {1}{U}: Return this card from your graveyard to the battlefield.
//	 Activate only if there are more cards in your graveyard than your
//	 library and only as a sorcery."
//
// The trigger is Darksteel Colossus's "put into a graveyard from anywhere"
// watch (a card moved, milled, discarded or countered there), scoped to its
// owner's graveyard; the trigger's controller is the owner (CR 108.4). The
// return is Bloodsoaked Champion's graveyard activation with a sorcery-speed
// gate and a graveyard-versus-library count checked as it is activated
// (CR 602.5b). The Kraken Hatchling is a real conjured card (ADR 0099
// amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "95019c17-996a-49c3-b7a7-5a1323e97135",
		Name:         "Paradox Kraken",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsPutIntoAGraveyardFromAnywhere("Paradox Kraken — conjure a card named Kraken Hatchling into your hand",
				effects.Do(effects.CheckConjure("Paradox Kraken",
					effects.Conjure{Names: []string{"Kraken Hatchling"}, Zone: game.ZoneHand}))),
		},
		Activated: []effects.ActivatedAbility{{
			Label:        "{1}{U}: Return this card from your graveyard to the battlefield. Activate only if there are more cards in your graveyard than your library and only as a sorcery.",
			Cost:         effects.ManaCost("{1}{U}"),
			Zones:        []game.ZoneKind{game.ZoneGraveyard},
			SorcerySpeed: true,
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				p := g.PlayerByIDForEffect(controller)
				return p != nil && p.Graveyard != nil && p.Library != nil && len(p.Graveyard.Cards) > len(p.Library.Cards)
			},
			Effect: effects.ReturnThisFromGraveyardToBattlefield,
		}},
	})
}
