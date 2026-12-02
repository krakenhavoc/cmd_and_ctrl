package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Llanowar Mentor — Creature — Elf Spellshaper {G}, 1/1 (Future Sight, S82,
// #5594):
//
//	"{G}, {T}, Discard a card: Create a 1/1 green Elf Druid creature token named
//	 Llanowar Elves. It has "{T}: Add {G}.""
//
// The Spellshaper cost (NemSpellshaperCost) and a token template whose printed
// ability is the mana ability (OldD088LlanowarElvesToken).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bc7b6508-6522-4772-93b0-3985e7e75048",
		Name:         "Llanowar Mentor",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}, {T}, Discard a card: Create a 1/1 green Elf Druid creature token named Llanowar Elves. It has \"{T}: Add {G}.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerValue},
			Cost:    effects.NemSpellshaperCost("{G}"),
			Effect:  effects.Do(effects.CreateToken{Template: effects.OldD088LlanowarElvesToken(), N: 1}),
		}},
	})
}
