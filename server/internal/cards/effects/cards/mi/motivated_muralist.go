package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Motivated Muralist — Creature — Dwarf Bard {1}{R}, 2/1 (Year of Duskmourn
// Aftermath, Arena Alchemy; #6479):
//
//	"Improvise
//	 When this creature enters, conjure a card named Inspiring Statuary into your
//	 hand."
//
// Improvise is the spell's tap cost (Spec.TapCost, CR 702.126); the trigger is
// one conjure into the hand.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "15db62f0-c955-4c04-bc76-47300da198d6",
		Name:         "Motivated Muralist",
		Completeness: effects.CompletenessFull,
		TapCost:      effects.Improvise(),
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Motivated Muralist — conjure a card named Inspiring Statuary into your hand",
				effects.Do(effects.CheckConjure("Motivated Muralist", effects.Conjure{Names: []string{"Inspiring Statuary"}, Zone: game.ZoneHand}))),
		},
	})
}
