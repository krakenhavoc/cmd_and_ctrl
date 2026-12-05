package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Staff of the Letter Magus — Artifact {3} (Unstable, S82 gap7 f169, #6479):
//
//	"As this artifact enters, choose a consonant other than N, R, S, or T.
//	 Whenever a player casts a spell, you gain 1 life for each time the chosen
//	 letter appears in that spell's name."
//
// The consonant is an as-enters option pick over the letters that are not
// vowels (the vowels are A, E, I, O, U and Y, CR 123.6e) and not N, R, S or T. A
// lowercase letter and its uppercase equivalent are the same letter (CR 123.6d).
// Every player's spell triggers it, and the count is read from the spell's name
// as the trigger resolves, so a face-down spell, which has no name (CR 708.2a),
// gains nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0dcf457-35fd-4380-bdeb-5fb492f00b0a",
		Name:         "Staff of the Letter Magus",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEntersAsking("Staff of the Letter Magus — choose a consonant other than N, R, S, or T", effects.F169Consonants("NRST")),
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast,
				func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
					return ev.Kind == game.EventCast
				},
				"Staff of the Letter Magus — you gain 1 life for each time the chosen letter appears in that spell's name",
				effects.F169SpellNameLettersGained),
		},
	})
}
