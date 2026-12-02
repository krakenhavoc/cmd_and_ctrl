package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Skirk Ridge Exhumer — Creature — Zombie Spellshaper {1}{B}, 1/1 (Future
// Sight, #5594):
//
//	"{B}, {T}, Discard a card: Create a 1/1 black Zombie Goblin creature token
//	 named Festering Goblin. It has "When this token dies, target creature gets
//	 -1/-1 until end of turn.""
//
// The mana, the tap and the discard are all costs (CR 602.2b); the token is the
// catalog's Festering Goblin, its dies trigger the token's own.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4ed9bccf-c655-426e-8192-65beab830fcd",
		Name:         "Skirk Ridge Exhumer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{B}, {T}, Discard a card: Create a 1/1 black Zombie Goblin creature token named Festering Goblin. It has \"When this token dies, target creature gets -1/-1 until end of turn.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Discards: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{B}"), effects.TapCost(), effects.DiscardACard()),
			Effect:  effects.Do(effects.CreateToken{Template: effects.OldD090FesteringGoblinToken(), N: 1}),
		}},
	})
}
