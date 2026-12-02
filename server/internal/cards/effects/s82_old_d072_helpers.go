package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_old_d072_helpers.go — S82 OLD gap batch d072 (Dissension, #5598).

// OldD072DamagedPlayerDiscardsThatMany is "that player discards cards equal to
// the damage" for a "deals combat damage to a player" trigger (Jagged Poppet's
// hellbent clause): the player the event hit chooses that many cards to
// discard (all of a smaller hand).
func OldD072DamagedPlayerDiscardsThatMany(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil || item.Trigger.Event.Amount <= 0 {
		return nil
	}
	g.QueueDiscardChoiceForEffect(game.DiscardPrompt{
		Player: item.Trigger.Event.Target,
		Source: item.SourceCardID,
		N:      item.Trigger.Event.Amount,
	})
	return nil
}
