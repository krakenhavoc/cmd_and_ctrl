package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skanos, Black Dragon Vassal — Legendary Creature — Dragon Ranger {4}{B}{G}, 5/5 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Menace
//	Whenever Skanos, Black Dragon Vassal attacks, another target attacking
//	creature gains menace and gets +X/+0 until end of turn, where X is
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
		OracleID:        "fb01a94f-4d8d-471d-b8e7-dce232af073d",
		Name:            "Skanos, Black Dragon Vassal",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089SkanosAttack("Skanos, Black Dragon Vassal — another target attacking creature gains menace and gets +X/+0 until end of turn", "menace", false),
		},
	})
}
