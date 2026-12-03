package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Avacyn and Griselbrand — Legendary Creature — Angel Demon {4}{W}{W}{B}{B},
// 8/8 (Unknown Event, S82 gap batch f051, #6479):
//
//	"Flying, vigilance, lifelink
//	 Pay 8 life: Each creature you control gains indestructible until end of
//	 turn. Then, draw a card for each creature you control."
//
// The life is the cost (CR 119.4, 118.3). The grant is one until-end-of-turn
// effect over the creatures its controller has as the ability resolves
// (CR 611.2c), then one card is drawn per creature that player controls, counted
// after the grant, as the "then" asks (CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9fddede8-927c-4dbc-a0fe-d47194c55e1a",
		Name:            "Avacyn and Griselbrand",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance", "lifelink"},
		Activated: []effects.ActivatedAbility{{
			Label:   "Pay 8 life: Each creature you control gains indestructible until end of turn. Then, draw a card for each creature you control.",
			Purpose: game.Purpose{Answers: game.AnswerSurvive, Saves: &game.Saves{Matches: game.SweepCreatures}},
			Cost:    effects.PayLife(8),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				mine := effects.And(effects.Creature(), effects.YouControl())
				if err := (effects.GrantKeywordUntilEOT{
					Match:    mine,
					Keywords: []string{"indestructible"},
					Label:    "Avacyn and Griselbrand — indestructible",
				}).Apply(ctx); err != nil {
					return err
				}
				n := len(effects.MatchingBattlefield(ctx, mine))
				if n <= 0 {
					return nil
				}
				return effects.DrawCards{N: n}.Apply(ctx)
			},
		}},
	})
}
