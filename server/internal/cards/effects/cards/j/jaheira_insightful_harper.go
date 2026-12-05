package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jaheira, Insightful Harper — Legendary Creature — Human Elf Druid {1}{G}{U},
// 3/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Jaheira, Harper Emissary (S7-07):
//
//	"Hexproof from artifacts and enchantments
//	 When this creature specializes, destroy up to one target artifact or
//	 enchantment. Scry 2."
//
// The trigger watches the specialization (WhenThisSpecializes): it goes on
// the stack when the card specializes, whichever zone it was in, with its
// target chosen then (CR 603.3d). Scry 2 is the controller's, after the destruction (the rider's Purpose is declared).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ba4721ba-a14d-43f0-9ee8-619e3f93666a",
		Name:            "Jaheira, Insightful Harper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof from artifacts", "hexproof from enchantments"},
		Purpose:         game.Purpose{Scry: 2},
		Triggered: []game.TriggeredAbility{
			effects.Gap7SpecializedJaheira("Jaheira, Insightful Harper — destroy up to one target artifact or enchantment; scry 2",
				effects.Gap7UpToOneArtifactOrEnchantment(),
				func(ctx *effects.Context) error { return effects.Scry{Player: ctx.Controller(), N: 2}.Apply(ctx) }),
		},
	})
}
