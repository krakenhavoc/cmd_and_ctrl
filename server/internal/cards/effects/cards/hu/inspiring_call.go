package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Inspiring Call — Instant {2}{G} (EDHREC rank 277):
//
//	"Draw a card for each creature you control with a +1/+1 counter
//	 on it. Those creatures gain indestructible until end of turn."
//
// Both halves read the same set — creatures the controller controls
// carrying a +1/+1 counter — so one predicate serves the draw count
// and GrantKeywordUntilEOT's affected-set snapshot (CR 611.2c) alike.
// The until-end-of-turn machinery is #279's, unblocked for the whole
// batch.
//
// The draw declares #6655's DrawsCounted fact (#7839), so the bot prices
// a cast by the countered creatures it counts: with none it draws
// nothing, and is not cast.
//
// It declares survive and not pump (#7985): it counts +1/+1 counters but
// puts none, so it raises no power or toughness, and smart auto-pass
// waits for blocks with it (ADR 0009's #7111 amendment).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9b9a10ff-5a5d-4df8-88aa-18d84ff9117c",
		Name:         "Inspiring Call",
		Purpose:      game.Purpose{Answers: game.AnswerSurvive, DrawsCounted: game.DrawCountCreaturesWithPlusOneCounter},
		Completeness: effects.CompletenessFull,
		OnResolve: effects.ResolveSteps(
			// The grant waits for a prompt the draw asks (CR 608.2c, #4155). Neither
			// step hands the count to the other: the grant counts again, and a draw
			// changes no creature's counters.
			effects.Instruction(func(ctx *effects.Context) error {
				return effects.DrawCards{Player: ctx.Controller(), N: inspiringCallCount(ctx)}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				if inspiringCallCount(ctx) == 0 {
					return nil
				}
				return effects.GrantKeywordUntilEOT{
					Match: func(g *game.Game, _ uuid.UUID, c game.Card) bool {
						return inspiringCallHasCounteredCreature(g, ctx.Controller(), c)
					},
					Keywords: []string{"indestructible"},
					Label:    "Inspiring Call — indestructible until end of turn",
				}.Apply(ctx)
			}),
		),
	})
}

// inspiringCallHasCounteredCreature is "a creature you control with a
// +1/+1 counter on it".
func inspiringCallHasCounteredCreature(_ *game.Game, controller uuid.UUID, c game.Card) bool {
	return c.Controller == controller && c.IsCreature() && c.Counters[game.CounterPlusOne] > 0
}

// inspiringCallCount is how many creatures the draw counts: those with a
// +1/+1 counter on them under your control. Both of the spell's steps read
// it from the game, since a piece cannot hand it to the next (#4155).
func inspiringCallCount(ctx *effects.Context) int {
	n := 0
	for _, c := range ctx.Game.BattlefieldCardsForEffect() {
		if !ctx.Game.SeesForEffect(ctx.Controller(), &c) {
			continue
		}
		if inspiringCallHasCounteredCreature(ctx.Game, ctx.Controller(), c) {
			n++
		}
	}
	return n
}
