package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Clickslither — Creature — Insect {1}{R}{R}{R}, 3/3 (Legions, S82 gap batch
// d031, #5609):
//
//	"Haste
//	 Sacrifice a Goblin: This creature gets +2/+2 and gains trample until end of
//	 turn."
//
// The cost is the sacrifice of one Goblin permanent (CR 701.21a) chosen as the
// ability is activated; it has no mana or tap, so it may be activated any number
// of times with priority. The boost applies only while the Clickslither is still
// the permanent that activated it (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "436f9a5d-ec26-4c88-9851-b88fe742fa67",
		Name:            "Clickslither",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a Goblin: This creature gets +2/+2 and gains trample until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump | game.AnswerSacOutlet},
			Cost:    effects.SacrificeN(1, "a Goblin", effects.HasSubtype("Goblin")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.GapB125PumpTrample(effects.NewContext(g, item), item.SourceCardID, 2, 2, "Clickslither")
			},
		}},
	})
}
