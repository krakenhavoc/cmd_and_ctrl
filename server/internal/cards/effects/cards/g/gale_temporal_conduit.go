package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gale, Temporal Conduit — Legendary Creature — Human Wizard {3}{U}{U}, 4/5
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f085, #6479):
//
//	"Whenever you cast an instant or sorcery spell, draw a card, then discard a
//	 card."
//
// A cast trigger over instants and sorceries (Balmor's) with the loot's own
// helper: the draw lands first so the drawn card can be discarded, and the
// discard is the controller's choice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "2807f9a9-34c2-4036-b726-312d2254ee7b",
		Name:         "Gale, Temporal Conduit",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.Or(effects.Instant(), effects.Sorcery()), "Gale, Temporal Conduit — draw a card, then discard a card",
				func(g *game.Game, item *game.StackItem) error { return effects.B16DrawThenDiscard(g, item, 1) }),
		},
	})
}
