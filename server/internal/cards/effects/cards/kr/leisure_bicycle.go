package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Leisure Bicycle — Artifact — Vehicle {2}, 2/1 (Unknown Event playtest, gap7
// f062, #6479):
//
//	"Whenever Leisure Bicycle attacks, target creature that crewed it this turn
//	 explores.
//	 Crew 1
//	 Cycling {2}"
//
// Getaway Car's attack trigger with an explore instead of the bounce: the target
// clause is CrewedThis, so a creature that did not crew it this turn, one that
// crewed a different Vehicle, and one that has left or come back as a new object
// are not offered (CR 400.7). It is not "up to one": with no crewer left the
// trigger is removed for want of a target (CR 603.3d). The explore is the
// crewer's own (CR 701.44a), so the counter lands on it. Crew 1 is the ordinary
// crew ability and Cycling {2} the shared cycling row.
//
// No simplification.
func init() {
	t := effects.Targeting(effects.WheneverThisAttacks("Leisure Bicycle — target creature that crewed it this turn explores", effects.TargetCreatureYouControlExplores),
		effects.TargetCreature("target creature that crewed it this turn"))
	t.Targets = effects.CrewedThis(effects.TargetCreature("target creature that crewed it this turn"))

	effects.Register(effects.Spec{
		OracleID:     "d4a911af-95fa-47a5-8564-cdf210120b01",
		Name:         "Leisure Bicycle",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Crew 1",
				Cost:    effects.CrewCost(1),
				Purpose: game.Purpose{Answers: game.AnswerAnimate},
				Effect:  effects.CrewEffect("Leisure Bicycle"),
			},
			effects.Cycling("{2}"),
		},
	})
}
