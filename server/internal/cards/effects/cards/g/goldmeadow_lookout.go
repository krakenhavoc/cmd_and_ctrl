package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goldmeadow Lookout — Creature — Kithkin Spellshaper {3}{W}, 2/2 (Future
// Sight, S82, #5594):
//
//	"{W}, {T}, Discard a card: Create a 1/1 white Kithkin Soldier creature
//	 token named Goldmeadow Harrier. It has "{W}, {T}: Tap target creature.""
//
// The Spellshaper cost (NemSpellshaperCost) and a token template carrying its
// printed tapper ability (OldD087GoldmeadowHarrierToken).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "28b2d31f-1ff7-4374-8ea3-0dd4a96c4a32",
		Name:         "Goldmeadow Lookout",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{W}, {T}, Discard a card: Create a 1/1 white Kithkin Soldier creature token named Goldmeadow Harrier. It has \"{W}, {T}: Tap target creature.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerValue},
			Cost:    effects.NemSpellshaperCost("{W}"),
			Effect:  effects.Do(effects.CreateToken{Template: effects.OldD087GoldmeadowHarrierToken(), N: 1}),
		}},
	})
}
