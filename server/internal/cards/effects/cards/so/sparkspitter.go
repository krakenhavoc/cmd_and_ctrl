package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sparkspitter — Creature — Elemental Spellshaper {2}{R}, 1/3 (Future Sight,
// #5594):
//
//	"{R}, {T}, Discard a card: Create a 3/1 red Elemental creature token named
//	 Spark Elemental. It has trample, haste, and "At the beginning of the end
//	 step, sacrifice this token.""
//
// The mana, the tap and the discard are costs (CR 602.2b); the token is the
// catalog's Spark Elemental, whose end-step trigger fires at every end step
// (the next one is this turn's, if the ability was activated before it).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0fbec99f-0e49-4211-a06e-edd783cf47da",
		Name:         "Sparkspitter",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{R}, {T}, Discard a card: Create a 3/1 red Elemental creature token named Spark Elemental. It has trample, haste, and \"At the beginning of the end step, sacrifice this token.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Discards: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{R}"), effects.TapCost(), effects.DiscardACard()),
			Effect:  effects.Do(effects.CreateToken{Template: effects.OldD091SparkElementalToken(), N: 1}),
		}},
	})
}
