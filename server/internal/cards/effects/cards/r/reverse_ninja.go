package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Reverse Ninja — Creature — Snake Ninja {1}{B}, 1/1 (Unknown Event, S82
// GAP10 seam S10-08, #6479):
//
//	"Deathtouch
//	 Ustujnin {B} ({B}, Return a blocking creature you control to hand: Put
//	 this card onto the battlefield from your hand blocking the same
//	 creature.)"
//
// Ustujnin is ninjutsu read backwards (s82_seam10_08_helpers.go): an
// activated ability from the hand whose cost returns a blocking creature,
// and the card enters blocking the creature that one was blocking, never
// declared as a blocker (CR 509.4).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ef59c3c6-4e99-4d84-9a94-878cc02326b9",
		Name:            "Reverse Ninja",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Activated:       []effects.ActivatedAbility{effects.Ustujnin("{B}")},
	})
}
