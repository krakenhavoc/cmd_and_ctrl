package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Head of the Class — Creature — Kithkin Cleric {W}{B}, 2/2 (Alchemy:
// Strixhaven, S82 GAP7 f131, #6479):
//
//	"The first spell you cast during each of your turns that targets a
//	 creature costs {W}{B} less to cast. This effect reduces only the
//	 amount of colored mana you pay.
//	 Repartee — Whenever you cast an instant or sorcery spell that targets
//	 a creature, this creature perpetually gets +1/+1."
//
// The cost reduction is Edgewalker's colours-only {W}{B} unit, applied to
// the first spell the controller casts on their own turn whose announced
// targets include a creature (a tally of such casts, bumped after the
// spell is priced like Acolyte of Bahamut's); it reads targets, so it sets
// ReadsTargets. Repartee is Informed Inkwright's trigger; the perpetual
// +1/+1 (S7-04) is the card's own and follows it into every zone.
//
// No simplification.
func init() {
	unit, err := game.ParseCost("{W}{B}")
	if err != nil {
		panic("effects.HeadOfTheClass: " + err.Error())
	}
	reduction := effects.CostsLess(1, "The first spell you cast during each of your turns that targets a creature costs {W}{B} less to cast. This effect reduces only the amount of colored mana you pay.",
		effects.YourSpell(), effects.Gap7FirstCreatureTargetingSpellOnYourTurn())
	reduction.Unit = &unit
	reduction.UnitColorsOnly = true
	reduction.ReadsTargets = true
	effects.Register(effects.Spec{
		OracleID:      "a3fd924a-2317-45ec-9ad0-b01383ef9f1b",
		Name:          "Head of the Class",
		Completeness:  effects.CompletenessFull,
		CostModifiers: []game.CostModifier{reduction},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.InformedInkwrightCast,
				"Head of the Class — Repartee: this creature perpetually gets +1/+1",
				effects.Do(effects.PerpetuallyModifySelf{Mods: []game.Mod{game.ModifyPTMod(1, 1)}})),
		},
	})
}
