package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Long-Forgotten Gohei — Artifact {3} (Champions of Kamigawa, S82 OLD gap
// batch d113, #5603):
//
//	"Arcane spells you cast cost {1} less to cast.
//	 Spirit creatures you control get +1/+1."
//
// Goblin Warchief's discount (one cost modifier, generic mana only, CR 601.2f)
// for the Arcane spell subtype, and a Spirit lord in the shape of Lord of
// Atlantis, limited to creatures its controller controls and counting the
// Gohei's own creatures only (it is not a creature).
//
// No simplification.
func init() {
	anthem := effects.TribalAnthem(effects.TribeFilter{Tribes: []string{"Spirit"}, YoursOnly: true}, 1, 1)
	anthem.Label = "Spirit creatures you control get +1/+1."
	effects.Register(effects.Spec{
		OracleID:     "897910d5-13a4-4e1d-8f83-235b773b8322",
		Name:         "Long-Forgotten Gohei",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Arcane spells you cast cost {1} less to cast.", effects.YourSpell(), effects.SpellOfCreatureType("Arcane")),
		},
		Static: []game.StaticAbility{anthem},
	})
}
