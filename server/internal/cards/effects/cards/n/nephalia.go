package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Nephalia — Plane — Innistrad (Planechase Anthology playtest, S82 GAP8 g002,
// #6479):
//
//	"At the beginning of your end step, mill seven cards. Then return a card
//	 at random from your graveyard to your hand.
//	 Whenever chaos ensues, return target card from your graveyard to your
//	 hand."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6). The
// end-step ability mills seven (a library of fewer mills what it has, CR
// 701.17b) and then returns one card chosen uniformly at random from the
// controller's whole graveyard, the milled cards included, with no choice and
// no target (the keyed random stream). The chaos ability (CR 311.7) targets a
// card in the planar controller's graveyard as it goes on the stack.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "72af7529-75bb-488f-801d-7148631b9e9b",
		Name:         "Nephalia",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Nephalia — mill seven cards, then return a card at random from your graveyard to your hand",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if err := (effects.MillCards{N: 7}).Apply(ctx); err != nil {
						return err
					}
					ids := effects.GraveyardIDs(g, item.Controller, nil)
					pick := effects.RandomPick(ctx, ids, 1)
					if len(pick) == 0 {
						return nil
					}
					return g.ReturnFromGraveyardForEffect(pick[0], game.ZoneHand)
				}),
			effects.Targeting(
				effects.WheneverChaosEnsues("Nephalia — return target card from your graveyard to your hand", effects.ReturnFirstLegalGraveyardTargetToHand),
				effects.TargetCardInGraveyard("target card from your graveyard", effects.YouOwn())),
		},
	})
}
