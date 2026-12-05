package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Kamachal, Ship's Mascot — Legendary Creature — Dinosaur Pirate {2}{R},
// 2/2 (Alchemy: Lost Caverns of Ixalan, S82 GAP7 f096, #6479):
//
//	"Menace
//	 {R}: Kamachal, Ship's Mascot gets +1/+0 until end of turn.
//	 Whenever Kamachal deals combat damage to a player, create a Treasure
//	 token. Then exile from that player's library a random card with mana
//	 value equal to the damage dealt. You may cast that card this turn."
//
// The damage dealt and the damaged player are read off the trigger's event;
// see OldF096KamachalHits for the random exile and its cast permission.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fd9328c4-6f8f-4c26-b71a-d9954c2d64bb",
		Name:            "Kamachal, Ship's Mascot",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Activated:       []effects.ActivatedAbility{effects.SelfPumpRow("Kamachal, Ship's Mascot", "{R}", 1, 0)},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Kamachal, Ship's Mascot — create a Treasure; exile a random card with that mana value from that player's library; you may cast it this turn",
				effects.OldF096KamachalHits),
		},
	})
}
