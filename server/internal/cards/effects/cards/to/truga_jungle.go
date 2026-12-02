package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Truga Jungle — Plane — Ergamon (Planechase Anthology, S82 gap7, #6479):
//
//	"All lands have "{T}: Add one mana of any color."
//	 Whenever chaos ensues, reveal the top three cards of your library. Put all
//	 land cards revealed this way into your hand and the rest on the bottom of
//	 your library in any order."
//
// A plane (ADR 0216 §6). The static is a layer-6 grant of the catalog's any-color
// mana bundle to every land on the battlefield, read from the command zone while
// the plane is face up (CR 901.7); each land's controller taps it for the mana.
// The chaos ability (CR 311.7) is Goblin Ringleader's shape: a public reveal, all
// the matching cards to the planar controller's hand, and the player orders the
// rest on the bottom.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d858e6db-9842-41d1-8006-574c8dcd98ed",
		Name:         "Truga Jungle",
		Completeness: effects.CompletenessFull,
		Grants:       []effects.AbilityGrant{effects.AnyColorManaGrant(trugaJungleAnyColor)},
		Static:       []game.StaticAbility{effects.GrantAbilities(func(target *game.Card, _ *game.Game, _ *game.Card) bool { return target.IsLand() }, trugaJungleAnyColor)},
		Triggered: []game.TriggeredAbility{
			effects.WheneverChaosEnsues("Truga Jungle — reveal the top three cards; lands to your hand, the rest on the bottom in any order",
				func(g *game.Game, item *game.StackItem) error {
					return effects.RevealTopThenTakeToHand(effects.NewContext(g, item), item.Controller, 3, effects.Land(),
						"Truga Jungle — the top three cards of your library")
				}),
		},
	})
}

// trugaJungleAnyColor is the granted bundle's key. An on-disk key.
const trugaJungleAnyColor = "truga-jungle/any-color-mana"
