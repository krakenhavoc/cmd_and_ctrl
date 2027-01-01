package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Myr Battlesphere — Artifact Creature — Myr Construct {7}:
//
//	"When this creature enters, create four 1/1 colorless Myr artifact
//	 creature tokens.
//	 Whenever this creature attacks, you may tap X untapped Myr you
//	 control. If you do, this creature gets +X/+0 until end of turn and
//	 deals X damage to the player or planeswalker it's attacking."
//
// The attack trigger is effects.MyrBattlesphereAttack, a declared step
// (game.FootprintTapSubtypePumpAndHitAttacked, #10321): see its file for
// how the pick, the tap and the damage are read.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c53ba31a-ba27-4e17-9a92-311acb1cab29",
		Name:         "Myr Battlesphere",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Myr Battlesphere — create four 1/1 colorless Myr artifact creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 colorless Myr artifact"), N: 4})),
			effects.AboutEventTarget(effects.WheneverThisAttacks("Myr Battlesphere — you may tap X untapped Myr you control",
				effects.Do(effects.MyrBattlesphereAttack{}))),
		},
	})
}
