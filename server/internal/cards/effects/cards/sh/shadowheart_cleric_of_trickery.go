package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shadowheart, Cleric of Trickery — Legendary Creature — Human Elf Cleric {1}{U}{B}, 4/4 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Deathtouch
//	 At the beginning of your end step, Shadowheart, Cleric of Trickery deals 1
//	 damage to each player.
//	 Whenever you lose life during your turn, draw a card."
//
// The end-step clause is one damage event from this creature to each player
// in turn order (CR 120.3), the controller included. The second ability triggers once per loss, on your own turn only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d92b853b-433b-4c76-9d39-d6796be8adda",
		Name:            "Shadowheart, Cleric of Trickery",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089ShadowheartEndStep("Shadowheart, Cleric of Trickery"),
			effects.OldF089YouLoseLifeOnYourTurn("Shadowheart, Cleric of Trickery — draw a card",
				effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
