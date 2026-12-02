package cardssh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Skittish Valesk — Creature — Beast {6}{R}, 5/5 (Onslaught, S82, #5610):
//
//	"At the beginning of your upkeep, flip a coin. If you lose the flip, turn
//	 this creature face down.
//	 Morph {5}{R}"
//
// The upkeep trigger asks its controller to call a coin (Fickle Efreet's
// keyed flip); on a lost flip the Valesk turns face down (CR 708.2a) if it is
// still the object that asked and still face up. The face-down cast and the
// turn-up are the keyword's.
//
// No simplification.
func init() {
	const label = "Skittish Valesk — flip a coin; if you lose the flip, turn this creature face down"
	effects.Register(effects.Spec{
		OracleID:         "d094f78b-acec-4181-9fee-ca523fb8ccc5",
		Name:             "Skittish Valesk",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{5}{R}")},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep(label, func(g *game.Game, item *game.StackItem) error {
				if g.AbilitySourceGoneForEffect(item) {
					return nil
				}
				g.FlipCoinForEffect(game.CoinFlipSpec{
					Flipper:  item.Controller,
					Source:   item.SourceCardID,
					Question: "Skittish Valesk — call the coin flip",
					ThenKey:  skittishValeskFlipped,
					Asked:    game.NewAskedItem(item),
				})
				return nil
			}),
		},
	})
}

// skittishValeskFlipped is "if you lose the flip, turn this creature face
// down". An on-disk key: never renamed, never reused.
var skittishValeskFlipped = effects.CoinFlipThen("coin-flip/s82-old-d051-skittish-valesk", func(ctx *effects.Context, r game.CoinFlipped) error {
	if effects.WonFirstFlip(r) || effects.SourceIsNewObject(ctx.Game, ctx.Item) {
		return nil
	}
	return effects.TurnFaceDown{Source: ctx.Source(), Targets: []uuid.UUID{ctx.Source()}}.Apply(ctx)
})
