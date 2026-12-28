package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stitcher's Supplier — Creature — Zombie {B}, 1/1 (EDHREC rank 622):
//
//	"When this creature enters or dies, mill three cards."
//
// The graveyard deck's one-drop: three cards in the yard on the way
// in and three more on the way out. "Enters or dies" is ONE printed
// ability with two trigger conditions, so it is one TriggeredAbility
// watching two event kinds (Sun Titan's "enters or attacks" is the
// precedent) — EventETB for the entry, and EventLTB gated by cardDied
// so a bounce or an exile does not count as dying.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7fd61a18-6e4f-40c5-aa00-3d101ec1ec82",
		Name:         "Stitcher's Supplier",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			supplierMill(),
		},
	})
}

// supplierMill is the one "enters or dies" trigger, marked Dies for the
// bot's block price (#6796).
func supplierMill() game.TriggeredAbility {
	t := effects.OnAny([]game.EventKind{game.EventETB, game.EventLTB}, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		if ev.Kind == game.EventETB {
			return ev.CardID == source.InstanceID
		}
		return effects.CardDied(ev, source)
	}, "Stitcher's Supplier — mill three cards", effects.Do(effects.MillCards{N: 3}))
	t.Dies = true
	t.OwnEntry = true // its entry half is its own alone (#9970)
	return t
}
