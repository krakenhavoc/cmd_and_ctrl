package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mossbridge Troll — Creature — Troll {5}{G}{G}, 5/5 (Shadowmoor, #5591):
//
//	"If this creature would be destroyed, regenerate it.
//	 Tap any number of untapped creatures you control other than this
//	 creature with total power 10 or greater: This creature gets +20/+20
//	 until end of turn."
//
// The first ability is the shared regeneration replacement (CR 701.19a,
// 614.8). The second's cost is the S82 total-power tap cost
// (game.AbilityCost.TapPower): any number of the controller's other
// untapped creatures whose total power, read as the cost is paid, is 10 or
// more (CR 118.3, 602.2b). Summoning sickness does not stop a creature
// being tapped for it (CR 302.6 is for its own {T}), the Troll itself can't
// be one of them, and nothing crews or saddles anything. With no tap of its
// own the ability may be activated again as long as the creatures can pay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "87aa466e-7985-40ff-bef6-dcae35fe0106",
		Name:         "Mossbridge Troll",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.RegenerateIfThisWouldBeDestroyed()},
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap any number of untapped creatures you control other than this creature with total power 10 or greater: This creature gets +20/+20 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerPump, Pump: &game.Pump{Power: 20, Toughness: 20}},
			Cost:    effects.TapOtherCreaturesWithTotalPower(10),
			Effect:  effects.ThisGetsUntilEndOfTurn(20, 20, "Mossbridge Troll — +20/+20"),
		}},
	})
}
