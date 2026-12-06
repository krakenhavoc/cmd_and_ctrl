package cardsst

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Surrender Your Thoughts — Scheme (Archenemy: Nicol Bolas, GAP7 batch f221,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, target opponent chooses self or
//	 others. If that player chooses self, that player discards four cards. If
//	 the player chooses others, each of your other opponents discards two
//	 cards."
//
// The targeted opponent answers as the ability resolves. Self makes them
// discard four (their choice of cards, CR 701.9a); others makes each of the
// archenemy's other opponents discard two. With the target gone the ability
// does nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fafc6079-e6a7-40b9-bbfb-d78c9fc5fda2",
		Name:         "Surrender Your Thoughts",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion("Surrender Your Thoughts — target opponent chooses self or others",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.OpponentTarget(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return effects.F221AskSelfOrOthers(ctx, opp, "Surrender Your Thoughts — choose self (you discard four cards) or others (each of the archenemy's other opponents discards two)", surrenderYourThoughtsAnswered)
				}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}

// surrenderYourThoughtsAnswered is the discard. An on-disk key: never
// renamed, never reused.
var surrenderYourThoughtsAnswered = effects.OptionPickThen("option-pick/surrender-your-thoughts-answer", func(ctx *effects.Context, r game.OptionPicked) error {
	self, ok := effects.F221ChoseSelf(r)
	if !ok {
		return nil
	}
	if self {
		ctx.Game.PlayersDiscardForEffect([]uuid.UUID{r.Chooser}, game.DiscardPrompt{Source: ctx.Source(), N: 4, Question: "Surrender Your Thoughts — discard four cards"})
		return nil
	}
	if others := effects.F221OtherOpponents(ctx, r.Chooser); len(others) > 0 {
		ctx.Game.PlayersDiscardForEffect(others, game.DiscardPrompt{Source: ctx.Source(), N: 2, Question: "Surrender Your Thoughts — discard two cards"})
	}
	return nil
})
