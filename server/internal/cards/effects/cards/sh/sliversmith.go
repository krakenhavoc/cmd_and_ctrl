package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sliversmith — Artifact Creature — Spellshaper {2}, 1/1 (Future Sight, #5594):
//
//	"{1}, {T}, Discard a card: Create a 1/1 colorless Sliver artifact creature
//	 token named Metallic Sliver."
//
// The mana, the tap and the discard are costs (CR 602.2b); the token is the
// catalog's Metallic Sliver.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "244443f0-c92b-4640-88b6-308b0312c8be",
		Name:         "Sliversmith",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, {T}, Discard a card: Create a 1/1 colorless Sliver artifact creature token named Metallic Sliver.",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Discards: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{1}"), effects.TapCost(), effects.DiscardACard()),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Sliver artifact Metallic Sliver"), N: 1}),
		}},
	})
}
