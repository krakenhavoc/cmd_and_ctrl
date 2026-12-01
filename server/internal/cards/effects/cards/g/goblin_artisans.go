package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Goblin Artisans — Creature — Goblin Artificer {R}, 1/1 (Antiquities, S82 OLD b887, #5640):
//
//	"{T}: Flip a coin. If you win the flip, draw a card. If you lose the flip, counter target artifact
//	 spell you control that isn't the target of an ability from another creature named Goblin
//	 Artisans."
//
// The artifact spell is chosen as the ability is activated, whatever the flip; its clause is judged then
// and again on resolution (CR 608.2b), and an ability from another Goblin Artisans already on the stack
// aiming at the same spell makes it illegal. A won flip draws and leaves the target alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ec85a375-fe38-4b11-af0e-f2b466181dd7",
		Name:         "Goblin Artisans",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{T}: Flip a coin. If you win the flip, draw a card. If you lose the flip, counter target artifact spell you control " +
				"that isn't the target of an ability from another creature named Goblin Artisans.",
			Cost: effects.TapCost(),
			Targets: effects.TargetSpell("target artifact spell you control that isn't the target of an ability from another creature named Goblin Artisans",
				effects.Artifact(), effects.YouControl(), effects.OldB887NotTargetedByAnotherGoblinArtisans()),
			Effect: effects.OldB887GoblinArtisansFlip,
		}},
	})
}
