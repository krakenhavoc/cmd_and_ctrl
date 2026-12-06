package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Dead Shall Serve — Scheme (Archenemy: Nicol Bolas, GAP7 batch f221,
// seam S7-19, #6479):
//
//	"When you set this scheme in motion, for each opponent, put up to one
//	 target creature card from that player's graveyard onto the battlefield
//	 under your control. Each of those creatures attacks its owner each
//	 combat if able."
//
// One optional target clause per opponent seat, each narrowed to the creature
// cards in that player's graveyard (F221OpponentGraveyardCreatureClauses). As
// the ability resolves each target still legal comes back under the
// archenemy's control and is bound to its owner by a requirement that lasts
// as long as that permanent does (CR 508.1d, 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "befbbcf1-b295-43f5-a4b6-f12ed505692c",
		Name:         "The Dead Shall Serve",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion("The Dead Shall Serve — for each opponent, put up to one target creature card from their graveyard onto the battlefield under your control; each attacks its owner each combat if able",
				func(g *game.Game, item *game.StackItem) error {
					return effects.F221ReanimateAttackingTheirOwners(effects.NewContext(g, item))
				}),
				effects.F221OpponentGraveyardCreatureClauses()),
		},
	})
}
