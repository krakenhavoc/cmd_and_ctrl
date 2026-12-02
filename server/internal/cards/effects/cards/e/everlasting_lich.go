package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Everlasting Lich — Creature — Zombie {2}{B}{B}{B}, 4/0 (Unfinity):
//
//	"Everlasting Lich can't block.
//	 Everlasting Lich can't die. (This creature has indestructible, can't
//	 be sacrificed, and doesn't go to the graveyard for having 0
//	 toughness.)"
//
// "Can't die" is the three parts its reminder text names: indestructible
// (the keyword), "can't be sacrificed" (the sacrifice route refuses it,
// CR 101.2) and an exemption from the toughness state-based action (CR
// 704.5f; game.Characteristic.NoDeathAtZeroToughness), so the 4/0 stays on
// the battlefield. Every other way off the battlefield (exile, bounce, the
// legend rule) still works, as the reminder says.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "749062ae-5a8d-4b99-8b86-4007bd3273aa",
		Name:            "Everlasting Lich",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"indestructible"},
		Static:          append([]game.StaticAbility{effects.RestrictSelf(game.CantBlock)}, effects.CantDieStatics()...),
	})
}
