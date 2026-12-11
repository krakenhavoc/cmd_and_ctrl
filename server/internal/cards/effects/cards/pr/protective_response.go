package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Protective Response — Instant {2}{W} (Lorwyn Eclipsed, #4458):
//
//	"Convoke (Your creatures can help cast this spell. Each creature you
//	 tap while casting this spell pays for {1} or one mana of that
//	 creature's color.)
//	 Destroy target attacking or blocking creature."
//
// Convoke is Appeal to Eirdu's TapCost. The target is any creature that is
// attacking or blocking (CR 506.4), judged as the spell resolves (CR
// 608.2b): a creature removed from combat in response is illegal. Tapping
// an attacker or blocker to convoke does not remove it from combat.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c840b89b-81be-4644-8bb5-35d14b1bc620",
		Name:         "Protective Response",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		TapCost:      effects.Convoke(),
		Targets:      effects.TargetCreature("target attacking or blocking creature", effects.AttackingOrBlocking()),
		OnResolve:    effects.DestroyTheTargetPermanent,
	})
}
