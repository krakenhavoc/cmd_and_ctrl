package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Leonin Battlemage — Creature — Cat Wizard {3}{W}, 2/3 (Darksteel, S82 OLD gap
// batch d065, #5605):
//
//	"{T}: Target creature gets +1/+1 until end of turn.
//	 Whenever you cast a spell, you may untap this creature."
//
// Baton of Courage's pump with a tap cost, and Ballynock Trapper's optional
// untap on a cast with no colour filter (any spell, the creature's own
// controller's only).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7c0e4731-d384-4f63-a36c-b571d8f79922",
		Name:         "Leonin Battlemage",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Target creature gets +1/+1 until end of turn.",
			Purpose: effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 1, 1)), game.AnswerPump),
			Cost:    effects.TapCost(),
			Targets: effects.TargetCreature("target creature"),
			Effect:  effects.BoostTargetUntilEOT("Leonin Battlemage — +1/+1", 1, 1),
		}},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.WheneverYouCast(nil, "Leonin Battlemage — untap it", effects.Do(effects.UntapThis{})),
				"Leonin Battlemage — untap this creature?"),
		},
	})
}
