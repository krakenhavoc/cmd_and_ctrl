package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Night Out in Vegas — Enchantment {2}{B}{B} (Unknown Event playtest, gap7 f064,
// #6479):
//
//	"At the beginning of your upkeep, choose one that hasn't been chosen —
//	 • Buffet — Create three Food tokens.
//	 • See a Show — Create two 2/2 white Performer creature tokens.
//	 • Play Games — Search your library for a card, put that card into your hand,
//	   discard a card at random, then shuffle.
//	 • Go to Sleep — You lose 15 life. Sacrifice Night Out in Vegas."
//
// Sol'Kanar the Tainted's ChooseOneNotChosen (ADR 0097): each bullet once for this
// object, remembered as the mode is chosen, and the memory ends when the permanent
// does (CR 400.7). Play Games searches with no quality, so the card must be found if
// the library has one; the library is shuffled at the end of the instruction, after
// the random discard. Go to Sleep's sacrifice is skipped for a Night Out that has left
// or come back as a new object.
//
// No simplification.
func init() {
	t := effects.AtYourUpkeep("Night Out in Vegas — choose one that hasn't been chosen", func(_ *game.Game, _ *game.StackItem) error { return nil })
	t.Modes = effects.ChooseOneNotChosen(
		effects.ModeDoing("Buffet — Create three Food tokens.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.CreateToken{Template: effects.FoodToken(), N: 3}.Apply(ctx)
		}),
		effects.ModeDoing("See a Show — Create two 2/2 white Performer creature tokens.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			return effects.CreateToken{Template: ctx.TextToken(effects.TokenCard("2/2 white Performer")), N: 2}.Apply(ctx)
		}),
		effects.ModeDoing("Play Games — Search your library for a card, put that card into your hand, discard a card at random, then shuffle.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				if err := (effects.SearchLibrary{
					Player: ctx.Controller(),
					Dest:   game.ZoneHand,
					Limit:  1,
					Reason: "Night Out in Vegas — a card",
				}).Apply(ctx); err != nil {
					return err
				}
				if err := (effects.DiscardCards{N: 1}).Apply(ctx); err != nil {
					return err
				}
				return ctx.Game.ShuffleLibraryForEffect(ctx.Controller())
			}),
		effects.ModeDoing("Go to Sleep — You lose 15 life. Sacrifice Night Out in Vegas.", nil, func(_ *game.StackItem, ctx *effects.Context, _ int) error {
			if err := ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), ctx.Controller(), -15); err != nil {
				return err
			}
			return effects.SacrificeThisIfStillHere(ctx)
		}),
	)
	effects.Register(effects.Spec{
		OracleID:     "2dd61a72-6478-471d-bb74-33adda530176",
		Name:         "Night Out in Vegas",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
	})
}
