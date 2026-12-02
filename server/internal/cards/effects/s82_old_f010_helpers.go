package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f010_helpers.go — shared bodies for gap7 batch f010 (#6479, S82).

// TheCardsOwnerLosesLife is "that player loses N life" for a trigger over a
// card that went to a graveyard (Liability, The Dark Barony): a graveyard is
// its owner's, so the player is the owner of the card the event names, and a
// card that can no longer be found does nothing (CR 608.2b).
func TheCardsOwnerLosesLife(n int) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		c, ok := g.LookupCardForEffect(item.Trigger.Event.CardID)
		if !ok {
			return nil
		}
		return g.ChangePlayerLifeForEffect(item.SourceCardID, c.Owner, -n)
	}
}
