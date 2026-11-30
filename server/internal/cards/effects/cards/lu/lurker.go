package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Lurker — Creature — Beast {2}{G}, 2/3 (The Dark, S82 OLD b861, #5638):
//
//	"This creature can't be the target of spells unless it attacked or blocked
//	this turn."
//
// The #6196 targeting bar, read live off the turn's attack and block
// records, so it lifts once Lurker is declared and stays lifted after combat.
// Abilities may always target it: only spells are barred.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4aedbbaf-b6ae-4bf0-84eb-31b0b28cfdfa",
		Name:         "Lurker",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.CantBeTargetedBySpellsUnlessItAttackedOrBlocked("This creature can't be the target of spells unless it attacked or blocked this turn."),
		},
	})
}
