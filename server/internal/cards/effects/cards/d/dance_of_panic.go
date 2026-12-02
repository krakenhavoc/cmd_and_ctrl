package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Dance of Panic — Enchantment, no mana cost (Xenagos boss deck, tdag, #6479):
//
//	"As long as five or more Revelers are on the battlefield, all Revelers have
//	 haste and attack each turn if able."
//
// Two layer-6 statics sharing one condition read through the layered view: five
// or more Revelers on the battlefield, whoever controls them. The attack
// requirement belongs to the enchantment (CR 508.1d).
//
// No simplification.
func init() {
	revelerCount := func(g *game.Game, source *game.Card) int { return len(effects.S82OldE006RevelersNow(g, source)) }
	applies := func(target *game.Card, g *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.HasSubtype(source.TextSubtype("Reveler")) && revelerCount(g, source) >= 5
	}
	effects.Register(effects.Spec{
		OracleID:     "ae863ce4-e490-436c-8d13-9c6a093a2790",
		Name:         "Dance of Panic",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.KeywordGrant(applies, "haste"),
			effects.AttacksEachCombatWhere(applies),
		},
	})
}
