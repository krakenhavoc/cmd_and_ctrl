package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flaming Gambit — Instant {X}{R} (Torment, S82 gap d003, #5612):
//
//	"Flaming Gambit deals X damage to target player or planeswalker. That player
//	 or that planeswalker's controller may choose a creature they control and have
//	 Flaming Gambit deal that damage to it instead.
//	 Flashback {X}{R}{R}"
//
// The choice is made as the spell resolves, by the player or the planeswalker's
// controller, before any damage is dealt (a RevealPick over their creatures with
// "none" allowed); the damage then goes to the creature or to the target. Flashback
// announces its own X.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "fab8c985-d7a9-41eb-9884-01128b97af5c",
		Name:             "Flaming Gambit",
		Completeness:     effects.CompletenessFull,
		XMatters:         true,
		Targets:          effects.TargetPlayerOrPlaneswalker(),
		Purpose:          effects.WithAnswers(effects.ForTargets(effects.DamageXToTarget(0)), game.AnswerRemove),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{X}{R}{R}")},
		OnResolve:        effects.S82OldD003FlamingGambit,
	})
}
