package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spellwild Ouphe — Creature — Ouphe {1}{G}, 1/3 (Future Sight, #5594):
//
//	"Spells that target this creature cost {2} less to cast."
//
// A cost reduction (CR 601.2f) on every spell, whoever casts it, that has this
// creature among its announced targets (Icefall Regent's read of the targets,
// the opposite way). The reduction takes generic mana only and stops at zero.
//
// No simplification.
func init() {
	reduction := effects.CostsLess(2, "Spells that target this creature cost {2} less to cast.", effects.ThatTargetThisPermanent())
	reduction.ReadsTargets = true
	effects.Register(effects.Spec{
		OracleID:      "13979fb6-91ba-4dd2-9bb9-8dbc7307d433",
		Name:          "Spellwild Ouphe",
		Completeness:  effects.CompletenessFull,
		CostModifiers: []game.CostModifier{reduction},
	})
}
