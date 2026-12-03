package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Managorger Phoenix — Creature — Phoenix {R}{R}, 2/2 (Alchemy: Historic
// Horizons, S82 GAP7 f116, #6479):
//
//	"Flying
//	 Managorger Phoenix can't block.
//	 Whenever you cast a spell, if Managorger Phoenix is in your graveyard,
//	 put a flame counter on Managorger Phoenix for each {R} in that spell's
//	 mana cost. If Managorger Phoenix has five or more flame counters on it,
//	 return it to the battlefield and it perpetually gets +1/+1."
//
// A graveyard trigger (CR 113.6k) on your spells, with the intervening "if"
// (CR 603.4) that the card is in your graveyard as it triggers and again as
// it resolves (the same object, CR 400.7). It counts the {R} symbols of the
// spell's printed mana cost (hybrid and Phyrexian symbols are not {R},
// CR 107.4), puts that many flame counters on the card where it lies, then,
// if there are five or more, returns it with a perpetual +1/+1 (S7-04). The
// counters go as it leaves the graveyard (CR 122.2), so it starts again.
//
// No simplification.
func init() {
	const label = "Managorger Phoenix — put a flame counter for each {R} in that spell's mana cost; at five or more, return it to the battlefield and it perpetually gets +1/+1"
	effects.Register(effects.Spec{
		OracleID:        "1ddfa356-9f8e-4052-a427-708bf48fc050",
		Name:            "Managorger Phoenix",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Static:          []game.StaticAbility{effects.RestrictSelf(game.CantBlock)},
		Triggered: []game.TriggeredAbility{
			effects.InGraveyard(effects.WheneverYouCast(nil, label, effects.Gap7F116ManagorgerFlame)),
		},
	})
}
