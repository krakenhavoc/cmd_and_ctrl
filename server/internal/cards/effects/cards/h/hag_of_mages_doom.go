package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hag of Mage's Doom — Creature — Hag Warlock {2}{B}, 2/2 (Alchemy Horizons:
// Baldur's Gate, S82 GAP7 f086, #6479):
//
//	"Warlocks you control have "Ward—Pay 2 life.""
//
// Winter, Cursed Rider's granted ward (WardGranted over a predicate read
// through the layers): each Warlock you control, the Hag included, triggers
// its own ward when an opponent's spell or ability targets it, and the
// opponent pays 2 life or the spell or ability is countered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0a0ea69d-6753-4222-8eee-d2bd73c7ff87",
		Name:         "Hag of Mage's Doom",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WardGranted(effects.WardLife(2), "Hag of Mage's Doom — Warlocks you control have ward, pay 2 life",
				func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.IsCreature() && target.HasSubtype(source.TextSubtype("Warlock")) && target.Controller == source.Controller
				}),
		},
	})
}
