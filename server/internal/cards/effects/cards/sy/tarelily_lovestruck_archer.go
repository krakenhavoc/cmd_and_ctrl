package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Tarelily, Lovestruck Archer — {1}{G}{W} Legendary Creature — Elf Archer 2/3
// (Unknown Event, S82 gap7 f071, #6479):
//
//	"Elves and/or Dwarf spells you cast cost {1} less to cast.
//	 Soulbond
//	 As long as this creature is paired with another creature, both creatures
//	 have reach. If that creature is a Dwarf, both creatures have lifelink."
//
// A cost reduction over two creature types (Ballyrush Banneret's
// predicate), the shared soulbond trigger, a paired reach grant and a
// lifelink grant that also reads the partner's types.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9f4cad96-079d-4791-9971-d7ebe43f5e04",
		Name:            "Tarelily, Lovestruck Archer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordSoulbond},
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Elves and/or Dwarf spells you cast cost {1} less to cast.",
				effects.YourSpell(), effects.SpellOfEitherCreatureType("Elf", "Dwarf")),
		},
		Triggered: effects.Soulbond("Tarelily, Lovestruck Archer"),
		Static: []game.StaticAbility{
			effects.PairedCreaturesHaveKeyword("As long as this creature is paired with another creature, both creatures have reach.", "reach"),
			func() game.StaticAbility {
				ab := effects.KeywordGrant(effects.PairedWithADwarf, "lifelink")
				ab.Label = "If the creature this is paired with is a Dwarf, both creatures have lifelink."
				return ab
			}(),
		},
	})
}
