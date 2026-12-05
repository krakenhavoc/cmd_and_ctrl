package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shadowheart, Cleric of Graves — Legendary Creature — Human Elf Cleric {1}{B}{B}, 4/4 (Baldur's Gate
// Heroes, Alchemy):
//
//	"Deathtouch, lifelink
//	 At the beginning of your end step, Shadowheart, Cleric of Graves deals 1
//	 damage to each player."
//
// The end-step clause is one damage event from this creature to each player
// in turn order (CR 120.3), the controller included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ed8336af-86e7-4261-bcae-795b0434a450",
		Name:            "Shadowheart, Cleric of Graves",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089ShadowheartEndStep("Shadowheart, Cleric of Graves"),
		},
	})
}
