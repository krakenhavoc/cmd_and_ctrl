package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Locket of Yesterdays — Artifact {1} (Time Spiral, #5596):
//
//	"Spells you cast cost {1} less to cast for each card with the same name as
//	 that spell in your graveyard."
//
// A reduction of generic mana (CR 601.2f) counted per spell as it is cast:
// the cards in the caster's graveyard that share the spell's name. A spell
// cast from the graveyard is not itself counted (it is on the stack, not in
// the graveyard). The reduction never touches coloured mana.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bfbfa8c1-5b03-40bb-8a4c-aedb768cb023",
		Name:         "Locket of Yesterdays",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLessEach(sameNameInYourGraveyard,
				"Spells you cast cost {1} less to cast for each card with the same name as that spell in your graveyard.",
				effects.YourSpell()),
		},
	})
}

// sameNameInYourGraveyard counts the cards in the caster's graveyard named
// like the spell being cast.
func sameNameInYourGraveyard(q game.CostQuery) int {
	if q.Game == nil {
		return 0
	}
	p := q.Game.PlayerByIDForEffect(q.Controller)
	if p == nil || p.Graveyard == nil {
		return 0
	}
	n := 0
	for _, c := range p.Graveyard.Cards {
		if c.InstanceID != q.Card.InstanceID && c.Name == q.Card.Name {
			n++
		}
	}
	return n
}
