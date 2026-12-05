package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shadowheart, Cleric of Order — Legendary Creature — Human Elf Cleric {1}{W}{B}, 4/4 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Deathtouch
//	 At the beginning of your end step, Shadowheart, Cleric of Order deals 1
//	 damage to each player.
//	 Whenever you lose life during your turn, create a 2/2 white Knight
//	 creature token."
//
// The end-step clause is one damage event from this creature to each player
// in turn order (CR 120.3), the controller included. The second ability triggers once per loss, on your own turn only.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ab2eb85c-a7ed-407e-b1b1-210735f8897c",
		Name:            "Shadowheart, Cleric of Order",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089ShadowheartEndStep("Shadowheart, Cleric of Order"),
			effects.OldF089YouLoseLifeOnYourTurn("Shadowheart, Cleric of Order — create a 2/2 white Knight creature token",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("2/2 white Knight"), N: 1})),
		},
	})
}
