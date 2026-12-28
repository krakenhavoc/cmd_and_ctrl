package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// DefendingPlayerOfThis is "defending player" for this creature's own "whenever
// this creature attacks" or "becomes blocked" trigger: the player it is
// attacking, or was attacking before it left combat (CR 508.5). The second is
// read off the trigger's event, so a creature that died, or whose card is back
// as a new object, still has the one it had. uuid.Nil when there is none.
func DefendingPlayerOfThis(g *game.Game, item *game.StackItem) uuid.UUID {
	if item == nil {
		return uuid.Nil
	}
	if !SourceIsNewObject(g, item) {
		if p := g.DefendingPlayerForAttackerForEffect(item.SourceCardID); p != uuid.Nil {
			return p
		}
	}
	if item.Trigger == nil {
		return uuid.Nil
	}
	switch ev := item.Trigger.Event; ev.Kind {
	case game.EventAttack:
		return DefendingPlayerOfAttack(g, ev)
	case game.EventBecomesBlocked:
		return ev.Actor
	}
	return uuid.Nil
}
