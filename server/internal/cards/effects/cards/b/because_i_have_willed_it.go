package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Because I Have Willed It — Ongoing Scheme (Archenemy: Nicol Bolas, GAP7
// batch f222, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Spells you cast cost {1} less to cast.
//	 At the beginning of your opponents' end step, if they cast four or more
//	 spells this turn, abandon this scheme."
//
// The reduction is a CR 601.2f cost modifier read from the face-up scheme. The
// trigger is each opponent's end step with an intervening "if" (CR 603.4) on
// that player's cast tally for the turn (every spell they cast, countered or
// not), checked as the end step begins and again as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "125b1dc2-020e-474e-8d8d-355b574dbddc",
		Name:         "Because I Have Willed It",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Spells you cast cost {1} less to cast.", effects.YourSpell()),
		},
		Triggered: []game.TriggeredAbility{
			effects.InterveningIf(becauseIHaveWilledItFour,
				effects.On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
					return effects.B14OpponentsEndStepBegan(ev, source, g) && g.CastTallyFor(ev.Actor).Total >= 4
				}, "Because I Have Willed It — abandon this scheme", func(g *game.Game, item *game.StackItem) error {
					effects.AbandonThisScheme(g, item)
					return nil
				})),
		},
	})
}

var becauseIHaveWilledItFour = effects.CondBoard{
	Name: "they cast four or more spells this turn",
	Test: func(ctx *effects.Context) bool {
		g := ctx.Game
		if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
			return false
		}
		return g.CastTallyFor(g.Seats[g.Turn.ActiveSeat].ID).Total >= 4
	},
}
