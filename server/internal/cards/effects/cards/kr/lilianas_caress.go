package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Liliana's Caress — Enchantment {1}{B} (EDHREC rank 2412):
//
//	"Whenever an opponent discards a card, that player loses 2 life."
//
// The discard deck's Megrim. Sangromancer's condition — the
// discarding player is the event's Actor, read at resolution off the
// item's carried trigger context (item.Trigger.Event.Actor, #1223) —
// with the loss going to that player. Once per card discarded, so a
// wheel that makes an opponent discard seven is fourteen life, as
// printed. Life loss, not damage: no prevention or doubler sees it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a4aec0d6-13fa-4709-b1a9-2f483f032744",
		Name:         "Liliana's Caress",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventDiscardCard},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B18OpponentDiscarded(ev, source, g)
			},
			Key: "Liliana's Caress — that player loses 2 life",
			Effect: func(g *game.Game, item *game.StackItem) error {
				return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Trigger.Event.Actor, -2)
			},
		}},
	})
}
