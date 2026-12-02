package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Savage Firecat — Creature — Elemental Cat {3}{R}{R}, 0/0 (Odyssey, S82 gap
// batch d020, #5613):
//
//	"Trample
//	 This creature enters with seven +1/+1 counters on it.
//	 Whenever you tap a land for mana, remove a +1/+1 counter from this
//	 creature."
//
// The entry counters are a self-replacement (CR 614.1c). The last line is an
// ordinary triggered ability on each land of yours tapped for mana (Manabarbs'
// event), not a mana ability, so it uses the stack; with no counter left it does
// nothing.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "084e11d9-dd1d-4e8e-afc1-9be4ee04a510",
		Name:            "Savage Firecat",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Replacements: []game.ReplacementEffect{
			effects.B10EntersWithCounters(game.CounterPlusOne, 7, "Savage Firecat: enters with seven +1/+1 counters on it"),
		},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventManaAbilityActivated},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B20LandTappedForMana(ev, g) && ev.Actor == source.Controller
			},
			Key:    "Savage Firecat — remove a +1/+1 counter from it",
			Effect: effects.RemoveACounterFromThis(game.CounterPlusOne),
		}},
	})
}
