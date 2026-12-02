package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Voidmage Prodigy — Creature — Human Wizard {U}{U}, 2/1 (Onslaught,
// #5610):
//
//	"{U}{U}, Sacrifice a Wizard: Counter target spell.
//	 Morph {U} (You may cast this card face down as a 2/2 creature for {3}.
//	 Turn it face up any time for its morph cost.)"
//
// Daring Apprentice's counter with Banquet Guests' mana-plus-sacrifice cost:
// any Wizard you control may be sacrificed, the Prodigy included (it is one).
// Face down it is a 2/2 with no ability and no Wizard type (CR 708.2), so
// the ability needs it turned face up for {U} (CR 702.37).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "7e2cacae-2934-4ff5-81c6-dfce7a2820ef",
		Name:             "Voidmage Prodigy",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}{U}, Sacrifice a Wizard: Counter target spell.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:    effects.Plus(effects.ManaCost("{U}{U}"), game.AbilityCost{SacrificeOther: effects.SacrificeSpec("a Wizard", effects.Subtype("Wizard"))}),
			Targets: effects.TargetSpell("target spell"),
			Effect:  effects.CounterTheChosenSpell,
		}},
	})
}
