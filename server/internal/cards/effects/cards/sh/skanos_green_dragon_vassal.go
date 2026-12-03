package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skanos, Green Dragon Vassal — Legendary Creature — Dragon Ranger {4}{G}{G}, 6/6 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Vigilance
//	Whenever Skanos, Green Dragon Vassal attacks, untap another target
//	attacking creature. It gets +X/+0 until end of turn, where X is Skanos's
//	power."
//
// The attack trigger targets another attacking creature as it goes on the
// stack. X is Skanos's power as the trigger resolves, or its last-known power
// if it has left (CR 608.2h); a target that is gone by resolution gets
// nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "26bf02c8-4478-4a18-8e40-793041030b98",
		Name:            "Skanos, Green Dragon Vassal",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089SkanosAttack("Skanos, Green Dragon Vassal — untap another target attacking creature; it gets +X/+0 until end of turn", "", true),
		},
	})
}
