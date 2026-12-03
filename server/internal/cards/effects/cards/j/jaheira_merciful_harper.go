package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jaheira, Merciful Harper — Legendary Creature — Human Elf Druid {1}{G}{G},
// 3/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Jaheira, Harper Emissary (S7-07):
//
//	"Hexproof from artifacts and enchantments
//	 When this creature specializes, destroy up to one target artifact or
//	 enchantment. You gain 4 life."
//
// The trigger watches the specialization (WhenThisSpecializes): it goes on
// the stack when the card specializes, whichever zone it was in, with its
// target chosen then (CR 603.3d). The life is gained whether or not anything was destroyed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "115d153e-4bdc-4fd6-81f8-0d77db7f657a",
		Name:            "Jaheira, Merciful Harper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof from artifacts", "hexproof from enchantments"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7SpecializedJaheira("Jaheira, Merciful Harper — destroy up to one target artifact or enchantment; you gain 4 life",
				effects.Gap7UpToOneArtifactOrEnchantment(),
				func(ctx *effects.Context) error {
					return effects.GainLife{Player: ctx.Controller(), Amount: 4}.Apply(ctx)
				}),
		},
	})
}
