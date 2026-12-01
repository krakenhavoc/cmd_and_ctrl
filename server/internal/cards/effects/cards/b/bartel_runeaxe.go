package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bartel Runeaxe — Legendary Creature — Giant Warrior {3}{B}{R}{G}, 6/5 (Legends, S82 OLD
// batch 875, #5639):
//
//	"Vigilance
//	 Bartel Runeaxe can't be the target of Aura spells."
//
// The #6196 source targeting bar (CantBeTargetedByAuraSpells): an Aura SPELL can't
// target it, and nothing else is barred (it is not protection).
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9beccf09-c024-408b-9f84-fe2c7462babb",
		Name:            "Bartel Runeaxe",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance"},
		Static: []game.StaticAbility{
			effects.CantBeTargetedByAuraSpells("Bartel Runeaxe can't be the target of Aura spells."),
		},
	})
}
