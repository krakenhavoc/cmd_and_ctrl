package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Mighty Will Fall — Scheme (Archenemy: Nicol Bolas, GAP7 batch f223, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, choose an opponent with the highest life
//	 total among your opponents. That player loses 7 life."
//
// The opponents tied for the most life are read as the ability resolves; one is
// the answer, several are a tie the archenemy breaks by choosing among them.
// The chosen opponent loses 7 life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9f6c10bd-a1ae-4ec6-b7d4-a93535c3e6c1",
		Name:         "The Mighty Will Fall",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouSetThisSchemeInMotion("The Mighty Will Fall — an opponent with the highest life total loses 7 life",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					most := effects.OpponentsWithTheMostLife(ctx)
					switch len(most) {
					case 0:
						return nil
					case 1:
						return g.ChangePlayerLifeForEffect(ctx.Source(), most[0], -7)
					}
					return effects.ChoosePlayer{
						Only:     most,
						Question: "The Mighty Will Fall — choose an opponent with the highest life total; they lose 7 life",
						Purpose:  game.ControlForHarm,
						ThenKey:  theMightyWillFallChosen,
					}.Apply(ctx)
				}),
		},
	})
}

// theMightyWillFallChosen is the tied opponent the archenemy chose. An on-disk
// key: never renamed, never reused.
var theMightyWillFallChosen = effects.ChoosePlayerThen("option-pick/the-mighty-will-fall-opponent", func(ctx *effects.Context, opp uuid.UUID, _ []uuid.UUID) error {
	if opp == uuid.Nil {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(ctx.Source(), opp, -7)
})
