package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lava, Axe — Sorcery {4}{R} (Unknown Event playtest):
//
//	"Spell commander
//	 Lava, Axe deals 5 damage to target player or planeswalker."
//
// "Spell commander (This card can be your commander. In Limited, it can partner like other monocolored legends.)": a deck-construction
// clause the deck checker reads off the oracle text (deck/commander_variants.go, S7-22); in the game the card is an ordinary spell that is
// cast from the command zone with the commander tax and goes back there (CR 903.8, CR 903.9a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b4672664-fb2e-4e43-b666-d5d6d8bc10bd",
		Name:         "Lava, Axe",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayerOrPlaneswalker(),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 5)),
		OnResolve:    effects.DamageToFirstTargetStep(5),
	})
}
