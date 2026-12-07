package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Maralen of the Mornsong Avatar — Vanguard (MTGO Vanguard, hand +0, life -3):
//
//	"At the beginning of the game, you may pay any amount of life.
//	 You can't draw cards.
//	 At the beginning of your draw step, look at the top X cards of your
//	 library, where X is the amount of life paid with Maralen of the
//	 Mornsong Avatar. Put one of them into your hand, then shuffle."
//
// A vanguard (CR 902.7, ADR 0232). The life is paid as the game begins
// (game.EventBeginGame) through a number prompt from zero to the player's
// life, and remembered as counters on the vanguard
// (game.AddVanguardCounterForEffect: a vanguard is in no card index). "You
// can't draw cards" is the draw limit at zero for its owner, read from the
// command zone; the draw-step look puts a card into hand, which is not a
// draw (CR 121.1). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1b6a621-acce-4789-87eb-d3ec932d3608",
		Name:         "Maralen of the Mornsong Avatar",
		Completeness: effects.CompletenessFull,
		DrawLimits: []game.DrawLimitStatic{{
			Label: "You can't draw cards.",
			Whose: game.DrawLimitYou,
			Max:   0,
		}},
		Triggered: []game.TriggeredAbility{
			effects.AtTheBeginningOfTheGame("Maralen of the Mornsong Avatar — you may pay any amount of life",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					p := g.PlayerByIDForEffect(item.Controller)
					if p == nil || p.Life <= 0 {
						return nil
					}
					return effects.ChooseNumber{
						Min:      0,
						Max:      p.Life,
						Question: "Maralen of the Mornsong Avatar — how much life do you pay?",
						Unit:     game.PayAmountOther,
						Then:     maralenAvatarPaid,
					}.Apply(ctx)
				}),
			effects.On(game.EventBeginDrawStep, effects.ByYou, "Maralen of the Mornsong Avatar — look at the top X cards of your library, where X is the amount of life paid; put one into your hand, then shuffle",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					x := g.VanguardCountersForEffect(item.SourceCardID, maralenAvatarLifePaid)
					if x <= 0 {
						return nil
					}
					return effects.TakeFromLibraryToHand{
						Player: ctx.Controller(),
						Cards:  g.LookAtTopOfLibraryForEffect(ctx.Controller(), x),
						Max:    1,
						Label:  "Maralen of the Mornsong Avatar — put one of them into your hand",
						Key:    maralenAvatarTake,
					}.Apply(ctx)
				}),
		},
	})
}

// maralenAvatarLifePaid is the counter kind that remembers the life paid.
const maralenAvatarLifePaid = "life paid"

// maralenAvatarPaid is the number prompt's branch: pay the life, remember
// it. An on-disk key: never renamed, never reused.
var maralenAvatarPaid = effects.NumberThen("number/s82-f228-maralen-avatar-life-paid", func(ctx *effects.Context, r game.NumberAnswer) error {
	if r.Number <= 0 {
		return nil
	}
	if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), r.Chooser, -r.Number); err != nil {
		return err
	}
	ctx.Game.AddVanguardCounterForEffect(ctx.Source(), maralenAvatarLifePaid, r.Number)
	return nil
})

// maralenAvatarTake is "put one of them into your hand, then shuffle": the
// rest stay in the library, which is then shuffled. An on-disk key.
var maralenAvatarTake = effects.RegisterTake("choose-cards/s82-f228-take-one-then-shuffle",
	effects.TakeDef{Then: func(g *game.Game, res effects.TakeFromLibraryResult) error {
		return g.ShuffleLibraryForEffect(res.Player)
	}})
