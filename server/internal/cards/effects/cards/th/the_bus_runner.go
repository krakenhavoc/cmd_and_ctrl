package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Bus Runner — Legendary Creature — Human Gamer {1}{B}{G}{U}, 3/4
// (Unknown Event, S82 gap8 g003, #6479):
//
//	"When The Bus Runner enters, create a 4/4 Desert Vehicle artifact land token
//	 with crew 2. Put eight hour counters on it. It has "{T}: Add {C}" and
//	 "Whenever this token or a Gamer you control becomes tapped, remove an hour
//	 counter from this token. Then if it has no hour counters on it, each opponent
//	 loses 1 life, you gain 1 life, and put eight hour counters on this token.""
//	 Ready to run (You can have two commanders if both have ready to run.)"
//
// Ready to run is a deck-construction rule read off the oracle text by
// internal/deck (commander_variants.go); in play it does nothing, as printed.
// The Desert Vehicle is described entirely by this card's text (owner answer Q18
// (a)), so its template is the text: a 4/4 colourless artifact land Vehicle with
// crew 2, the mana ability and the tapped trigger, which counts down eight hours
// and then drains one life for each of the controller's opponents. The counters
// are put on it after it exists, as a keyed tail. Any Gamer its controller
// controls counts, The Bus Runner included, and a creature tapped to crew pays
// the hour as it becomes tapped.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bb880c24-2c75-4f27-b2e0-2b44309f5a17",
		Name:         "The Bus Runner",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("The Bus Runner — create a 4/4 Desert Vehicle artifact land token with crew 2 and put eight hour counters on it",
				effects.CreateDesertVehicleWithHours),
		},
	})
}
