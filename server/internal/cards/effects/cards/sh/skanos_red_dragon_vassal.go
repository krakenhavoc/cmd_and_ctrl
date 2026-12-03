package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skanos, Red Dragon Vassal — Legendary Creature — Dragon Ranger {4}{R}{G}, 5/5 (Baldur's Gate
// Heroes, Alchemy):
//
//	"First strike
//	Whenever Skanos, Red Dragon Vassal attacks, another target attacking
//	creature gains first strike and gets +X/+0 until end of turn, where X is
//	Skanos's power."
//
// The attack trigger targets another attacking creature as it goes on the
// stack. X is Skanos's power as the trigger resolves, or its last-known power
// if it has left (CR 608.2h); a target that is gone by resolution gets
// nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6a421d7e-94e1-458e-a12a-5fcb46f0bcce",
		Name:            "Skanos, Red Dragon Vassal",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089SkanosAttack("Skanos, Red Dragon Vassal — another target attacking creature gains first strike and gets +X/+0 until end of turn", "first strike", false),
		},
	})
}
