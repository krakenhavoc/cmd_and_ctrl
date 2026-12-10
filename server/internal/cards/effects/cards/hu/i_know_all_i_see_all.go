package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// I Know All, I See All — Ongoing Scheme (Archenemy: Nicol Bolas, GAP7 batch
// f219, seam S7-19, #6479):
//
//	"(An ongoing scheme remains face up until it's abandoned.)
//	 Untap all permanents you control during each opponent's untap step.
//	 At the beginning of each end step, if three or more cards were put into
//	 your graveyard this turn from anywhere, abandon this scheme."
//
// The untap permission is Seedborn Muse's, read from the face-up scheme in the
// command zone as an emblem's is (CR 314.4): every permanent the archenemy
// controls untaps during each other player's untap step. The end-step trigger
// fires at every player's end step (CR 513.1), is an intervening "if" (CR 603.4)
// read from the archenemy's per-turn tally of cards put into their graveyard from
// anywhere, and is checked again as it resolves.
//
// No simplification.
func init() {
	const name = "I Know All, I See All"
	effects.Register(effects.Spec{
		OracleID:     "cce855c0-9632-4338-ace6-fcdfba564b0f",
		Name:         name,
		Completeness: effects.CompletenessFull,
		UntapStep: []game.UntapStepPermission{
			effects.UntapDuringEachOtherPlayersUntapStep(name+" — untap all permanents you control", nil),
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBeginEndStep, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return g.CardsToGraveyardThisTurn(source.Controller) >= 3
			}, name+" — abandon this scheme",
				func(g *game.Game, item *game.StackItem) error {
					if g.CardsToGraveyardThisTurn(item.Controller) >= 3 {
						effects.AbandonThisScheme(g, item)
					}
					return nil
				}),
		},
	})
}
