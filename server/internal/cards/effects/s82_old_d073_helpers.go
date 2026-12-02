package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d073_helpers.go — shared bodies for the Dissension gap batch d073.

// ThatPlayerDiscardsACard is "that player discards a card" for a trigger whose
// event names the player as its target (Pain Magnification's damage event): the
// damaged player chooses the card (DiscardOne).
func ThatPlayerDiscardsACard(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	return DiscardOne(g, item, item.Trigger.Event.Target)
}
