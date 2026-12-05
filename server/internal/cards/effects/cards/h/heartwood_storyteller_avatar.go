package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Heartwood Storyteller Avatar — Vanguard (MTGO Vanguard, hand -1, life
// +4):
//
//	"The first creature spell you cast each turn costs {1} less to cast.
//	 The first noncreature spell each opponent casts each turn costs {1}
//	 more to cast."
//
// Two cost modifiers, priced from the command zone (CR 902.7, ADR 0232).
// "First" reads the caster's own spells cast this turn. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "96a78b38-114e-4048-943a-a8173d5cb214",
		Name:         "Heartwood Storyteller Avatar",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "The first creature spell you cast each turn costs {1} less to cast.",
				effects.YourSpell(), effects.CreatureSpell(), effects.NoCreatureSpellCastYetThisTurn()),
			effects.CostsMore(1, "The first noncreature spell each opponent casts each turn costs {1} more to cast.",
				effects.OpponentsSpell(), effects.NoncreatureSpell(), effects.NoNoncreatureSpellCastYetThisTurn()),
		},
	})
}
