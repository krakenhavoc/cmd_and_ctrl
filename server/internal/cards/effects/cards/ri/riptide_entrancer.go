package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Riptide Entrancer — Creature — Human Wizard {1}{U}{U}, 1/1 (Onslaught, S82, #5610):
//
//	"Whenever this creature deals combat damage to a player, you may
//	 sacrifice it. If you do, gain control of target creature that player
//	 controls. (This effect lasts indefinitely.)
//	 Morph {U}{U}"
//
// Blind Zealot's shape: the target is chosen among the damaged player's
// creatures as the trigger goes on the stack, and control changes only if
// the Entrancer was really sacrificed. The theft has no stated duration
// (CR 611.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "d0bf59a2-347c-4c3e-85cf-b27a2af77192",
		Name:             "Riptide Entrancer",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{U}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(effects.WheneverThisDealsCombatDamageToAPlayer(
				"Riptide Entrancer — you may sacrifice it; if you do, gain control of target creature that player controls",
				effects.SacrificeThisThen("then/s82-old-d049-riptide-entrancer-steal", effects.GainControlOfTheFirstLegalCardTarget)),
				effects.ControlledByThatPlayer(effects.TargetCreature("target creature that player controls"))),
				"Riptide Entrancer — sacrifice it to gain control of target creature that player controls?"),
		},
	})
}
