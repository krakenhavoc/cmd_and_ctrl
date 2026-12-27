package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cooped Up — Enchantment — Aura {1}{W} (Wilds of Eldraine, #4471):
//
//	"Enchant creature
//	 Enchanted creature can't attack or block.
//	 {2}{W}: Exile enchanted creature."
//
// Pacifism's restriction plus an activated ability of the Aura itself: only its
// controller may activate it (the ruling, and the default). "Enchanted creature"
// is read as the ability resolves, from the Aura where it is, or, if the Aura
// has left the battlefield in response, from its last-known information
// (CR 608.2h, the creature it was attached to as it last existed).
//
// No simplification.
func init() {
	Register(Spec{
		OracleID:     "3e8bcb44-b875-4fe4-b96f-97a20cbfec93",
		Name:         "Cooped Up",
		Completeness: CompletenessFull,
		Targets:      EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Static: []game.StaticAbility{
			RestrictAttached(game.CantAttackOrBlock),
		},
		Activated: []ActivatedAbility{{
			Label:   "{2}{W}: Exile enchanted creature.",
			Cost:    ManaCost("{2}{W}"),
			Purpose: game.Purpose{Answers: game.AnswerRemove, ExilesHost: true},
			Effect:  CoopedUpExileEnchanted,
		}},
	})
}

// coopedUpHost is the creature the ability's Aura enchants: the live
// host, or, once the Aura has left, the creature it was attached to as it last
// existed, if that creature is still the same object on the battlefield
// (LastAttachedHost). uuid.Nil for none.
func CoopedUpHost(g *game.Game, item *game.StackItem) uuid.UUID {
	if host := LastAttachedHost(g, item); host != nil {
		return host.InstanceID
	}
	return uuid.Nil
}
