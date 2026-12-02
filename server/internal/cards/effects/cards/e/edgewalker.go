package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Edgewalker — Creature — Human Cleric {1}{W}{B}, 2/2 (Scourge, S82 older-set
// gap d027, #5608):
//
//	"Cleric spells you cast cost {W}{B} less to cast. This effect reduces only
//	 the amount of colored mana you pay. (For example, if you cast a Cleric
//	 spell with mana cost {1}{W}, it costs {1} to cast.)"
//
// Ragemonger's colored-only reduction for a different unit and type. The type
// word is read off the Edgewalker's text (CR 612.2).
//
// No simplification.
func init() {
	unit, err := game.ParseCost("{W}{B}")
	if err != nil {
		panic("effects.Edgewalker: " + err.Error())
	}
	reduction := effects.CostsLess(1, "Cleric spells you cast cost {W}{B} less to cast. This effect reduces only the amount of colored mana you pay.",
		effects.YourSpell(), func(q game.CostQuery) bool { return q.Card.HasSubtype(q.Source.TextSubtype("Cleric")) })
	reduction.Unit = &unit
	reduction.UnitColorsOnly = true
	effects.Register(effects.Spec{
		OracleID:      "71a7f695-06b9-461d-9646-ffb975b375fc",
		Name:          "Edgewalker",
		Completeness:  effects.CompletenessFull,
		CostModifiers: []game.CostModifier{reduction},
	})
}
