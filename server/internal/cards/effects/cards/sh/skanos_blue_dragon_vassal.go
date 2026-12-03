package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skanos, Blue Dragon Vassal — Legendary Creature — Dragon Ranger {4}{G}{U}, 4/4 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Flying
//	Whenever Skanos, Blue Dragon Vassal attacks, another target attacking
//	creature gains flying and gets +X/+0 until end of turn, where X is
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
		OracleID:        "a49f5823-23dd-497a-a557-3477fe764a72",
		Name:            "Skanos, Blue Dragon Vassal",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089SkanosAttack("Skanos, Blue Dragon Vassal — another target attacking creature gains flying and gets +X/+0 until end of turn", "flying", false),
		},
	})
}
