package cardsbu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Centrifuge — Artifact — Attraction (Unfinity, S82 seam S8-10, #6479):
//
//	"Visit — Each player draws a card from the library of the player to
//	 their right. You create three Treasure tokens."
//
// A visit ability (CR 702.159a). Each player still in the game, the active
// player first and then in turn order (CR 121.2c), draws one card from the
// library of the player to their right (effects.DrawFromTheRightStep): a
// draw by that player in every respect (CR 121.1), whose card is the top
// card of the other library (seam S8-10). Each draw waits for the one
// before it, and the Treasures come after the last (CR 608.2c).
//
// No simplification.
const centrifugeName = "Centrifuge"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "c0ef6700-0fd2-4a22-b2c2-2dd91d6fc6d5",
		Name:         centrifugeName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit(centrifugeName, func(g *game.Game, item *game.StackItem) error {
				return centrifugeFrom(g, 0, item.Controller, item.SourceCardID)
			}),
		},
	})
}

// centrifugeStep is the draw continuation: the next player's draw, or the
// Treasures. An on-disk key, registered in init.
var centrifugeStep game.DrawThenRef

func init() {
	centrifugeStep = game.RegisterDrawThen("centrifuge/next-draw", func(g *game.Game, d game.DrawThen) error {
		return centrifugeFrom(g, d.N, d.Player, d.Source)
	})
}

// centrifugeFrom draws for the walk's i-th player, or, with every player
// done, creates the three Treasures for the visiting player.
func centrifugeFrom(g *game.Game, i int, you, source uuid.UUID) error {
	done, err := effects.DrawFromTheRightStep(g, i, centrifugeStep, you, source)
	if err != nil || !done {
		return err
	}
	if p := g.PlayerByIDForEffect(you); p == nil || p.Eliminated {
		return nil
	}
	return effects.TreasureTokens(g, you, 3)
}
