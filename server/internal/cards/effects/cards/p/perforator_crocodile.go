package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Perforator Crocodile — Creature — Crocodile {3}{B}{B}{B}, 6/5 (Mystery Booster Commander,
// S82 gap batch d126, #5460):
//
//	"When Perforator Crocodile enters, for each creature your opponents
//	 control, conjure a card named Stab Wound onto the battlefield attached
//	 to that creature.
//	 Cycling {1}{B}"
//
// The conjure is the #5948 Alchemy action with a per-card host
// (game.ConjureSpec.AttachTo): every Stab Wound enters as a real Aura card
// attached to its creature, so its -2/-2 and upkeep life loss are Stab
// Wound's own catalog entry. A creature an opponent controls that has gone
// by the time the ability resolves gets none (the clause counts creatures
// as it resolves).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f4f925ad-c2d6-496f-b4ff-ca07a6ea0562",
		Name:         "Perforator Crocodile",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.Cycling("{1}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Perforator Crocodile — for each creature your opponents control, conjure a card named Stab Wound onto the battlefield attached to that creature",
				effects.Do(effects.CheckConjureAttachedToEach("Perforator Crocodile", effects.ConjureAttachedToEachOpponentCreature{Name: "Stab Wound"}))),
		},
	})
}
