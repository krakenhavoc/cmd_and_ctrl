package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mobilization — Enchantment {2}{W} (Commander 2014, S82 gap batch c013,
// #5553):
//
//	"Soldier creatures have vigilance.
//	 {2}{W}: Create a 1/1 white Soldier creature token."
//
// The static is a layer-6 keyword grant over every Soldier creature on the
// battlefield, whoever controls it (Zombie Master's shape); the token is the
// printed 1/1 white Soldier.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6b8119e9-a9a9-4349-be32-adcb84b8eb79",
		Name:         "Mobilization",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.TribalKeywordGrant(effects.TribeFilter{Tribes: []string{"Soldier"}}, "vigilance")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}{W}: Create a 1/1 white Soldier creature token.",
			Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 1, CreatureTokens: 1},
			Cost:    effects.ManaCost("{2}{W}"),
			Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white Soldier"), N: 1}),
		}},
	})
}
