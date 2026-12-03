package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Inys Haen — Plane — Cridhe (March of the Machine Commander, S82 gap7 f001,
// #6479):
//
//	"When you planeswalk to Inys Haen and at the beginning of your upkeep,
//	 mill three cards.
//	 When you planeswalk away from Inys Haen, each player returns all land
//	 cards from their graveyard to the battlefield tapped.
//	 Whenever chaos ensues, return target nonland card from your graveyard
//	 to your hand."
//
// A plane (ADR 0216 §6), controlled by the planar controller (CR 901.6). The
// first is ONE ability with two trigger conditions; the planar controller
// mills (CR 701.17). The second looks back at the plane that has just left
// the face-up set (CR 901.11b) and returns every land card in every
// graveyard at once, each under its owner's control (its graveyard's
// player), tapped. The chaos ability (CR 311.7) targets a card in the planar
// controller's graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "61c5f2cb-f39c-487c-9786-a8dad4663f4f",
		Name:         "Inys Haen",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("Inys Haen — mill three cards", effects.Do(effects.MillCards{N: 3})),
			effects.WhenYouPlaneswalkAwayFromThis("Inys Haen — each player returns all land cards from their graveyard to the battlefield tapped",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.AllGraveyardsCardIDs(ctx, game.Card.IsLand)
					if len(ids) == 0 {
						return nil
					}
					return effects.ReturnFromGraveyardTogether{Targets: ids, Tapped: true}.Apply(ctx)
				}),
			effects.Targeting(effects.WheneverChaosEnsues("Inys Haen — return target nonland card from your graveyard to your hand", effects.ReturnTargetCardToHand),
				effects.TargetCardInGraveyard("target nonland card from your graveyard", effects.YouOwn(), effects.Nonland())),
		},
	})
}
