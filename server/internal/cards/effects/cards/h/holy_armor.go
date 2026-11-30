package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Holy Armor — Enchantment — Aura {W} (Limited Edition Alpha, S82 OLD batch 896, #5642):
//
//	"Enchant creature
//	 Enchanted creature gets +0/+2.
//	 {W}: Enchanted creature gets +0/+1 until end of turn."
//
// A layer 7c modification that follows the Aura, and an Aura ability whose boost goes to the creature
// the Aura is attached to as the ability resolves, ending at cleanup (CR 514.2).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "912164c2-b4d4-42e3-a10e-903b8c7b2e6d",
		Name:         "Holy Armor",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Static:       []game.StaticAbility{effects.PumpAttached(0, 2)},
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}: Enchanted creature gets +0/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Cost:    effects.ManaCost("{W}"),
			Effect:  effects.S82OldB399PumpEnchanted("Holy Armor", 0, 1),
		}},
	})
}
