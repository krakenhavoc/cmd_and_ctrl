package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bramblearmor Brawler — Creature — Raccoon Warrior {2}{G}{G}, 5/5 (Alchemy:
// Bloomburrow, S82 GAP7 f117, #6479):
//
//	"This spell can't be countered.
//	 Trample
//	 Whenever an opponent casts a noncreature spell, creature cards in your
//	 library perpetually get +1/+1."
//
// Every creature card in the controller's library gets one perpetual +1/+1
// (S7-04) per noncreature spell an opponent casts; nothing is revealed or
// shuffled. The "can't be countered" clause is the spell's own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e942ac2b-eba2-46b2-b6c6-6f07883a3965",
		Name:            "Bramblearmor Brawler",
		Completeness:    effects.CompletenessFull,
		CantBeCountered: true,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.AnOpponentCast(effects.Not(effects.Creature())),
				"Bramblearmor Brawler — creature cards in your library perpetually get +1/+1", effects.Gap7F117LibraryCreaturesGrow),
		},
	})
}
