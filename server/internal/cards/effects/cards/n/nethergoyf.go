package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nethergoyf — Creature — Lhurgoyf {B}, */1+* (Modern Horizons 3):
//
//	"Nethergoyf's power is equal to the number of card types among cards
//	 in your graveyard and its toughness is equal to that number plus 1.
//	 Escape—{2}{B}, Exile any number of other cards from your graveyard
//	 with four or more card types among them. (You may cast this card
//	 from your graveyard for its escape cost.)"
//
// The size is Consuming Blob's layer 7a characteristic-defining ability
// (CR 604.3), counting its controller's graveyard. The escape cost is
// EscapeWithCardTypes (#6084): any number of other graveyard cards named
// on alt_cost_ids, enough once four or more card types are among them
// (CR 702.138a). The spell is on the stack before the cost is paid (CR
// 601.2a), so it is never among the cards it exiles. Like every escape
// it carries no exile-on-leaving-the-stack clause: an escaped Nethergoyf
// that dies goes back to the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "040cbd8a-a9e5-454b-a5ae-9b66bb66b8e9",
		Name:         "Nethergoyf",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.ConsumingBlobCardTypesCDA("Power is the number of card types among cards in your graveyard; toughness is that plus 1."),
		},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.EscapeWithCardTypes("{2}{B}", 4)},
	})
}
