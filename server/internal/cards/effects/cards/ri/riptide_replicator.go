package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riptide Replicator — Artifact {X}{4} (Onslaught, S82, #5610):
//
//	"As this artifact enters, choose a color and a creature type.
//	 This artifact enters with X charge counters on it.
//	 {4}, {T}: Create an X/X creature token of the chosen color and type,
//	 where X is the number of charge counters on this artifact."
//
// Volrath's Laboratory's two as-enters choices (colour on Card.ChosenColor,
// type on Card.NamedTribe) with Walking Ballista's cast-X entry counters
// (charge counters here). The token is sized by the counters as the ability
// resolves, as the artifact last existed if it has left (CR 608.2h); with
// either choice unanswered it creates nothing (the weaker direction).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f526ce8a-27f5-4785-aed3-944b080c9c1a",
		Name:         "Riptide Replicator",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		AsEnters: func(card *game.Card, ctx *effects.Context) error {
			if err := effects.ChooseColorAsEnters(game.ColorForBenefit, "Riptide Replicator")(card, ctx); err != nil {
				return err
			}
			return effects.ChooseCreatureTypeAsEnters("Riptide Replicator")(card, ctx)
		},
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.XCounters(game.CounterCharge)},
		Activated: []effects.ActivatedAbility{{
			Label:   "{4}, {T}: Create an X/X creature token of the chosen color and type, where X is the number of charge counters on this artifact.",
			Purpose: game.Purpose{Answers: game.AnswerMakesBlocker},
			Cost:    effects.Plus(effects.ManaCost("{4}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				x := effects.CountersOnThisAsItResolves(game.CounterCharge)(ctx)
				src, ok := ctx.SourcePermanent() // CR 608.2h, #9113
				if !ok || src.ChosenColor == "" || src.NamedTribe == "" {
					return nil
				}
				token := effects.RuleDefinedToken(game.Card{
					Name:      src.NamedTribe,
					TypeLine:  "Token Creature — " + src.NamedTribe,
					Power:     x,
					Toughness: x,
					Colors:    []string{src.ChosenColor},
				})
				return g.CreateTokenForEffect(item.Controller, token, 1)
			},
		}},
	})
}
