package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Major Teroh — Legendary Creature — Bird Soldier {3}{W}, 2/3 (Torment, S82 gap
// d004, #5612):
//
//	"Flying
//	 {3}{W}{W}, Sacrifice Major Teroh: Exile all black creatures."
//
// Angel of the Dire Hour's exile sweep over the black creatures there are as the
// ability resolves, whoever controls them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fb52dbf1-0cbc-4e1d-8ded-0498b529b4b8",
		Name:            "Major Teroh",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{W}{W}, Sacrifice Major Teroh: Exile all black creatures.",
			Purpose: game.Purpose{Answers: game.AnswerRemove, Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepExile, Partial: true}},
			Cost:    effects.Plus(effects.ManaCost("{3}{W}{W}"), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.ExileAllMatching{Match: effects.And(effects.Creature(), effects.OfColor("B"))}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
