package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jaheira, Ruthless Harper — Legendary Creature — Human Elf Druid {1}{B}{G},
// 3/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Jaheira, Harper Emissary (S7-07):
//
//	"Hexproof from artifacts and enchantments
//	 When this creature specializes, destroy up to one target artifact or
//	 enchantment. Each opponent loses 3 life."
//
// The trigger watches the specialization (WhenThisSpecializes): it goes on
// the stack when the card specializes, whichever zone it was in, with its
// target chosen then (CR 603.3d). Each opponent loses the life whether or not anything was destroyed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5d86f79f-9982-4c89-ad8b-4d59fd76c940",
		Name:            "Jaheira, Ruthless Harper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof from artifacts", "hexproof from enchantments"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7SpecializedJaheira("Jaheira, Ruthless Harper — destroy up to one target artifact or enchantment; each opponent loses 3 life",
				effects.Gap7UpToOneArtifactOrEnchantment(),
				func(ctx *effects.Context) error { return effects.EachOpponentLosesLife{N: 3}.Apply(ctx) }),
		},
	})
}
