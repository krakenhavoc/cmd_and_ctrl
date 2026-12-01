package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Gaea's Touch — Enchantment {G}{G} (The Dark, S82 OLD b863, #5638):
//
//	"{0}: You may put a basic Forest card from your hand onto the battlefield.
//	 Activate only as a sorcery and only once each turn.
//	 Sacrifice this enchantment: Add {G}{G}."
//
// The first is Murasa Rootgrazer's put-from-hand with the card narrowed to a
// basic Forest (a land card in hand has printed characteristics) and Bound by
// Moonsilver's sorcery-speed, once-each-turn gate; the land arrives untapped
// and the "may" is the controller's. The second is a mana ability (CR 605.1a)
// whose cost is the sacrifice of its own source.
//
// No simplification.
func init() {
	const label = "{0}: You may put a basic Forest card from your hand onto the battlefield. Activate only as a sorcery and only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "ddd053ea-5b91-4def-a003-2e297a170d99",
		Name:         "Gaea's Touch",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        label,
			Purpose:      game.Purpose{Lands: 1},
			Cost:         effects.ManaCost("{0}"),
			SorcerySpeed: true,
			Condition:    effects.OncePerTurnActivation(label),
			Effect: effects.Do(effects.PutFromHandOntoBattlefield{
				Match: func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
					return effects.IsBasicLand(c) && c.HasSubtypeWord("Forest")
				},
				Optional: true,
				Label:    "Gaea's Touch — you may put a basic Forest card from your hand onto the battlefield",
			}),
		}},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Sacrifice: true},
			Produced: "{G}{G}",
			Label:    "Sacrifice this enchantment: Add {G}{G}.",
		}},
	})
}
