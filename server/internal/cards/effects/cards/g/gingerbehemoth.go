package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gingerbehemoth — Artifact Creature — Food Golem {6}, 6/6 (Unknown Event, S82
// gap7 batch f058, #6479):
//
//	"Gingerbehemoth costs {2} less to cast for each Food you've sacrificed this
//	 turn.
//	 Vigilance, trample
//	 {4}, {T}, Sacrifice Gingerbehemoth: You gain 6 life."
//
// Hollow One's self cost reduction over the turn's tally of Foods the caster
// sacrificed (Game.SacrificedWithSubtypeThisTurn, token Foods included); the
// reduction is generic mana only. The activated ability is a plain cost-and-gain.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "e153174a-8b71-4fb4-8dc8-2495cf2624be",
		Name:            "Gingerbehemoth",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance", "trample"},
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(func(q game.CostQuery) int {
				if q.Game == nil {
					return 0
				}
				return 2 * q.Game.SacrificedWithSubtypeThisTurn(q.Controller, "Food")
			}, "This spell costs {2} less to cast for each Food you've sacrificed this turn."),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, {T}, Sacrifice Gingerbehemoth: You gain 6 life.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost(), effects.SacrificeThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.GainLife{Player: item.Controller, Amount: 6}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
