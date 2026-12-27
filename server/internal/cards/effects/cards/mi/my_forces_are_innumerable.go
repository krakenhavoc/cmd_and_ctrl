package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Forces Are Innumerable — Ongoing Scheme (Archenemy: Nicol Bolas, GAP7
// batch f223, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 At the beginning of your end step, create a 3/3 black Horror creature
//	 token.
//	 At the beginning of your opponents' end step, they may sacrifice two
//	 creatures of their choice. If they do, abandon this scheme."
//
// Two printed triggers. The first is the archenemy's own end step. The second
// is each opponent's: that player (the active player) is offered the payment of
// two creatures of their choice and, only if they can and do pay it, the
// scheme is abandoned (CR 118.3: an opponent with fewer than two creatures is
// not asked).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a713aff7-149d-4a98-9fc3-c0df37f63929",
		Name:         "My Forces Are Innumerable",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("My Forces Are Innumerable — create a 3/3 black Horror",
				effects.Do(effects.CreateToken{Template: effects.F221HorrorToken(), N: 1})),
			effects.On(game.EventBeginEndStep, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B14OpponentsEndStepBegan(ev, source, g)
			}, "My Forces Are Innumerable — they may sacrifice two creatures; if they do, abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					if g.Turn.ActiveSeat < 0 || g.Turn.ActiveSeat >= len(g.Seats) {
						return nil
					}
					return effects.MayPay{
						Chooser:  g.Seats[g.Turn.ActiveSeat].ID,
						Pay:      effects.SacrificePayment(2, "creature", "creatures", game.PermanentQuery{Types: []string{"creature"}}),
						Question: "My Forces Are Innumerable — sacrifice two creatures to abandon this scheme?",
						Then:     myForcesAreInnumerableAbandon,
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}

// myForcesAreInnumerableAbandon is the paid branch: abandon this scheme. An
// on-disk key: never renamed, never reused.
var myForcesAreInnumerableAbandon = effects.PayUnlessBranches("pay-unless/my-forces-are-innumerable-abandon",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		ctx.Game.AbandonSchemeForEffect(ctx.Source())
		return nil
	}, nil)
