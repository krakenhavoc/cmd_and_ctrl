package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shadowheart, Cleric of War — Legendary Creature — Human Elf Cleric {1}{B}{R}, 4/4 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Deathtouch
//	 At the beginning of your end step, Shadowheart, Cleric of War deals 1
//	 damage to each player.
//	 Whenever you lose life during your turn, Shadowheart deals that much
//	 damage to each opponent."
//
// The end-step clause is one damage event from this creature to each player
// in turn order (CR 120.3), the controller included. "That much" is the life
// just lost, carried on the trigger: one trigger per loss, on your own turn
// only, and an opponent's loss is not yours.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7e124d4d-ca0c-4c26-b3b4-8b3665dd0a5b",
		Name:            "Shadowheart, Cleric of War",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089ShadowheartEndStep("Shadowheart, Cleric of War"),
			effects.OldF089YouLoseLifeOnYourTurnThatMuch("Shadowheart, Cleric of War — deals that much damage to each opponent",
				effects.OldF089DamageEachOpponentThatMuch),
		},
	})
}
