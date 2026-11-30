package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bone Flute — Artifact {3} (The Dark, S82 OLD b859, #5638):
//
//	"{2}, {T}: All creatures get -1/-0 until end of turn."
//
// Fyndhorn Pollen's sweep: the creatures on the battlefield as the ability resolves, every controller's
// (CR 611.2c), lose 1 power until end of turn. An artifact's {T} is not held off by summoning sickness.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8664a004-d786-4357-8856-2f8f5a9ae24d",
		Name:         "Bone Flute",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{2}, {T}: All creatures get -1/-0 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 1}},
			Cost:    effects.Plus(effects.ManaCost("{2}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.BoostUntilEOT{Match: effects.Creature(), Power: -1, Label: "Bone Flute — -1/-0 until end of turn"}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
