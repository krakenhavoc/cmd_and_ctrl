package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Cloudseeder — Creature — Faerie Spellshaper {1}{U}, 1/1 (Future Sight, S82,
// #5594):
//
//	"Flying
//	 {U}, {T}, Discard a card: Create a 1/1 blue Faerie creature token named
//	 Cloud Sprite. It has flying and "This token can block only creatures
//	 with flying.""
//
// The Spellshaper cost (NemSpellshaperCost: the {T} is a creature's, so it
// waits out summoning sickness) and a token template carrying its printed
// block restriction (OldD086CloudSpriteToken).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4ba75d9e-e3f1-424a-95ca-37784b8d9479",
		Name:            "Cloudseeder",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, {T}, Discard a card: Create a 1/1 blue Faerie creature token named Cloud Sprite. It has flying and \"This token can block only creatures with flying.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerValue},
			Cost:    effects.NemSpellshaperCost("{U}"),
			Effect:  effects.Do(effects.CreateToken{Template: effects.OldD086CloudSpriteToken(), N: 1}),
		}},
	})
}
