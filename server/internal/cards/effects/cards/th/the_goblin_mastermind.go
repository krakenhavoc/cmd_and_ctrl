package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Goblin Mastermind — Legendary Creature — Goblin Wizard {2}{B}{R}, 3/3
// (Unknown Event playtest; S82 GAP11 seam S11-11, batch k011, #6479):
//
//	"As long as you control The Goblin Mastermind or it's your commander,
//	 permanents you control are Kindred Goblins in addition to their other
//	 types. The same is true for spells you control and cards that you own
//	 that aren't on the battlefield.
//	 Whenever The Goblin Mastermind deals combat damage to a player, you
//	 create a token that's a copy of one of Skirk Prospector, Goblin Lackey,
//	 Goblin Piledriver, Goblin Warchief, Boggart Harbinger, or Goblin
//	 Ringleader, chosen at random."
//
// The first ability is three layer-4 statics (permanents you control, spells
// you control, cards you own off the battlefield), each adding the kindred
// card type and the Goblin creature type (CR 205.2a, 308.1). Each is marked
// WhileCommander (game/commander_statics.go), so it works from the
// battlefield as any static does ("as long as you control") and from every
// other zone while the card is its owner's commander, which the card stays
// through every zone change (CR 903.3). A Mastermind an opponent controls
// works for that opponent, as the battlefield's "you" is its controller.
//
// The random copy is The Wise Sable's (CreateTokenCopyOfRandomOneOf); all six
// are catalog cards, so the draw is among the six (owner answer Q2 (a)).
//
// No simplification.
func init() {
	kindredGoblin := effects.AddKindredOfType("Goblin")
	effects.Register(effects.Spec{
		OracleID:     "6662d30d-6ca5-4c32-a1c1-43fe4de2b96b",
		Name:         "The Goblin Mastermind",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:          "Permanents you control are Kindred Goblins in addition to their other types.",
				Layer:          game.Layer4Type,
				WhileCommander: true,
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.Controller == source.Controller
				},
				Apply: kindredGoblin,
			},
			{
				Label:          "Spells you control are Kindred Goblins in addition to their other types.",
				Layer:          game.Layer4Type,
				WhileCommander: true,
				AffectsZones:   effects.SpellsOnTheStack(),
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.Controller == source.Controller
				},
				Apply: kindredGoblin,
			},
			{
				Label:          "Cards you own that aren't on the battlefield are Kindred Goblins in addition to their other types.",
				Layer:          game.Layer4Type,
				WhileCommander: true,
				AffectsZones:   effects.CardsOffTheBattlefield(),
				AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return target.Owner == source.Controller
				},
				Apply: kindredGoblin,
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("The Goblin Mastermind — create a token that's a copy of a random Goblin",
				func(g *game.Game, item *game.StackItem) error {
					return effects.CreateTokenCopyOfRandomOneOf(effects.NewContext(g, item), []string{
						"c18013e4-0b99-44e3-a2b2-027ace68723a", // Skirk Prospector
						"213fbbdd-f1bc-4bba-9124-7b26e9a706c8", // Goblin Lackey
						"4d74d12b-1ffb-482f-8bac-635a8d4d32e9", // Goblin Piledriver
						"39882df0-c20f-469d-94ba-1617224e71a1", // Goblin Warchief
						"56508ae7-6013-4149-8935-96b8d5091baa", // Boggart Harbinger
						"4100e486-0d27-436c-8429-76bc2c1a26ab", // Goblin Ringleader
					})
				}),
		},
	})
}
