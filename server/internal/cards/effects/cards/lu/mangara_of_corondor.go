package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mangara of Corondor — Legendary Creature — Human Wizard {1}{W}{W}, 1/1
// (Battlebond, S82 gap batch c009, #5529):
//
//	"{T}: Exile Mangara and target permanent."
//
// Giant Trap Door Spider's both-exiled resolution (SpiderExileB831): the
// target is re-checked as the ability resolves (CR 608.2b) and Mangara is
// exiled whether or not it is still legal; Mangara itself may be the target.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a5789b3-68a2-4079-8ec5-3b5e1d2c739b",
		Name:         "Mangara of Corondor",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Exile Mangara and target permanent.",
			Purpose: game.Purpose{Answers: game.AnswerRemove},
			Cost:    effects.TapCost(),
			Targets: effects.TargetPermanent("target permanent"),
			Effect:  effects.SpiderExileB831,
		}},
	})
}
