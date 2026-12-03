package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Predatory Sludge — Creature — Ooze {2}{B}, 3/3 (Alchemy):
//
//	"Menace
//	 As Predatory Sludge enters the battlefield, choose a permanent you don't
//	 control. When the chosen permanent is put into a graveyard from the
//	 battlefield, conjure a card named Predatory Sludge into your hand."
//
// The choice is mandatory when a permanent an opponent controls exists
// (ChooseRequiredPermanentAsEnters), stored as the object chosen (CR 400.7);
// the trigger watches that object go from the battlefield to a graveyard. The
// conjured Sludge is a real card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6c95edf1-4afe-4573-909b-b6154e66b985",
		Name:            "Predatory Sludge",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		AsEnters:        effects.ChooseRequiredPermanentAsEnters("Predatory Sludge — choose a permanent you don't control", effects.OpponentControls()),
		Triggered: []game.TriggeredAbility{
			effects.WhenTheChosenPermanentIsPutIntoAGraveyard("Predatory Sludge — conjure a card named Predatory Sludge into your hand",
				effects.Do(effects.CheckConjure("Predatory Sludge",
					effects.Conjure{Names: []string{"Predatory Sludge"}, Zone: game.ZoneHand}))),
		},
	})
}
