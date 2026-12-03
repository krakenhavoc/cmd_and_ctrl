package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jaheira, Stirring Harper — Legendary Creature — Human Elf Druid
// {1}{R}{G}, 3/4 (Alchemy Horizons: Baldur's Gate, S82 GAP7 f139, #6479), a
// specialized Jaheira, Harper Emissary (S7-07):
//
//	"Hexproof from artifacts and enchantments
//	 When this creature specializes, destroy up to one target artifact or
//	 enchantment. You get a one-time boon with "When you cast a creature
//	 spell, it perpetually gets +1/+0 and gains haste.""
//
// The trigger watches the specialization (WhenThisSpecializes). The boon is
// an EmblemSpec{Boon: true} with one trigger, Valiant Farewell's shape (the
// boon is gone as it triggers): the next creature spell's card perpetually
// gets +1/+0 and perpetually gains haste (S7-04), only while it is still that
// spell (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "1551e394-da71-460b-8878-812eb60506a6",
		Name:            "Jaheira, Stirring Harper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"hexproof from artifacts", "hexproof from enchantments"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7SpecializedJaheira("Jaheira, Stirring Harper — destroy up to one target artifact or enchantment; you get a one-time boon",
				effects.Gap7UpToOneArtifactOrEnchantment(),
				func(ctx *effects.Context) error { return effects.CreateEmblem{}.Apply(ctx) }),
		},
		Emblem: &effects.EmblemSpec{
			Label: "Jaheira, Stirring Harper boon",
			Text:  "When you cast a creature spell, it perpetually gets +1/+0 and gains haste.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.Gap7BoonCreatureSpellPerpetualPTAndKeyword("Jaheira, Stirring Harper boon — that creature perpetually gets +1/+0 and gains haste", 1, 0, "haste"),
			},
		},
	})
}
