package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Swooping Talon — Creature — Bird Soldier {4}{W}{W}, 2/6 (Legions, #5609):
//
//	"Flying
//	 {1}: This creature loses flying until end of turn.
//	 Provoke (Whenever this creature attacks, you may have target creature
//	 defending player controls untap and block it if able.)"
//
// Flying is a printed keyword; the loss is Ribbon Snake's layer-6
// ability-removing effect with its own timestamp, here activatable only by the
// Talon's controller; provoke is Brontotherium's constructor.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c292d5cc-b6f4-4bb5-bc74-ff67e0643293",
		Name:            "Swooping Talon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}: This creature loses flying until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerCombatGrant},
			Cost:    effects.ManaCost("{1}"),
			Effect:  effects.ThisLosesKeywordUntilEndOfTurn("flying", "Swooping Talon — loses flying until end of turn"),
		}},
		Triggered: []game.TriggeredAbility{effects.Provoke()},
	})
}
