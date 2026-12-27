package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gods' Eye, Gate to the Reikai — Legendary Land (Betrayers of Kamigawa,
// #5602):
//
//	"{T}: Add {C}.
//	 When Gods' Eye is put into a graveyard from the battlefield, create a
//	 1/1 colorless Spirit creature token."
//
// Dunes of the Dead's shape: "put into a graveyard from the battlefield"
// is the land's own dies-style leave trigger (WhenThisDies), whatever
// put it there — a sacrifice, a destruction or the legend rule (CR
// 704.5j). The token is the shared 1/1 colorless Spirit row.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a66008c9-1ede-4dcf-8d35-6c0ed2390996",
		Name:         "Gods' Eye, Gate to the Reikai",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{C}",
			Label:    "Add {C}",
		}},
		Triggered: []game.TriggeredAbility{
			// #8834: the Spirit it leaves, declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Gods' Eye, Gate to the Reikai — create a 1/1 colorless Spirit creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Spirit"), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
		},
	})
}
