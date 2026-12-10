package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nekrataal Avatar — Vanguard (MTGO Vanguard, hand -1, life -4):
//
//	"Creature spells you cast cost {B} less to cast. This effect reduces
//	 only the amount of colored mana you pay."
//
// A cost modifier of a vanguard, working from the command zone (CR 902.7,
// ADR 0232). The reduction removes one black mana from the cost and never
// the generic part (CR 601.2f). No simplification.
func init() {
	unit, err := game.ParseCost("{B}")
	if err != nil {
		panic("effects.NekrataalAvatar: " + err.Error())
	}
	reduction := effects.CostsLess(1, "Creature spells you cast cost {B} less to cast. This effect reduces only the amount of colored mana you pay.",
		effects.YourSpell(), effects.CreatureSpell())
	reduction.Unit = &unit
	reduction.UnitColorsOnly = true
	effects.Register(effects.Spec{
		OracleID:      "61ec9b93-8c0c-4d8b-9fc1-f5205965a3b7",
		Name:          "Nekrataal Avatar",
		Completeness:  effects.CompletenessFull,
		CostModifiers: []game.CostModifier{reduction},
	})
}
