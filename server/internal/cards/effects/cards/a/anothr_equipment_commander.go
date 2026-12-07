package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ano'thr, Equipment Commander — Legendary Creature — Kor Warrior {R}{W},
// 2/2 (Unknown Event playtest, S82 GAP8 g058, seam S8-33, #6479):
//
//	"As Ano'thr, Equipment Commander enters the battlefield, choose two
//	 abilities for it to gain —
//	 • Equipment spells you cast cost {1} less to cast.
//	 • Equip costs you pay cost {1} less.
//	 • Equipped creatures you control get +1/+1.
//	 • Equipped creatures you control have haste."
//
// The as-enters prompt (CR 614.12, ChooseOptionAsEnters) offers the six
// pairs of two different bullets, each answer the two bullets' words joined
// by game.ChosenOptionSeparator, and each bullet's ability carries the S8-33
// gate game.ChosenOptionAmong(word): it exists while its word is one of the
// two chosen. Before the answer neither ability exists (the weaker
// direction, for no observable time), and the choice is per-permanent state,
// so a copy chooses for itself as it enters and a new object chooses again.
//
// No simplification.

// The bullets' words, in printed order.
const (
	anothrEquipmentSpells = "Equipment spells you cast cost {1} less"
	anothrEquipCosts      = "Equip costs you pay cost {1} less"
	anothrPump            = "Equipped creatures you control get +1/+1"
	anothrHaste           = "Equipped creatures you control have haste"
)

func init() {
	equipped := func(t *game.Card, g *game.Game, s *game.Card) bool {
		return t.Controller == s.Controller && effects.IsEquippedCreature(g, *t)
	}
	spells := effects.CostsLess(1, anothrEquipmentSpells+".", effects.YourSpell(), effects.EquipmentSpell())
	spells.ActiveWhen = game.ChosenOptionAmong(anothrEquipmentSpells)
	equip := effects.EquipAbilitiesYouActivateCostLess(1, anothrEquipCosts+".")
	equip.ActiveWhen = game.ChosenOptionAmong(anothrEquipCosts)
	pump := effects.B16Anthem(equipped, 1, 1)
	pump.ActiveWhen = game.ChosenOptionAmong(anothrPump)
	haste := effects.KeywordGrant(equipped, "haste")
	haste.ActiveWhen = game.ChosenOptionAmong(anothrHaste)
	effects.Register(effects.Spec{
		OracleID:      "17443db8-f734-41fd-a799-640c3fdcf78e",
		Name:          "Ano'thr, Equipment Commander",
		Completeness:  effects.CompletenessFull,
		AsEnters:      effects.ChooseOptionAsEnters("Ano'thr, Equipment Commander — choose two abilities", effects.ChooseTwoOptions(anothrEquipmentSpells, anothrEquipCosts, anothrPump, anothrHaste)...),
		CostModifiers: []game.CostModifier{spells, equip},
		Static:        []game.StaticAbility{pump, haste},
	})
}
