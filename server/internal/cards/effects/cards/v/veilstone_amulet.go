package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Veilstone Amulet — Artifact {3} (Future Sight, #5594):
//
//	"Whenever you cast a spell, creatures you control can't be the targets of
//	 spells or abilities your opponents control this turn."
//
// A cast trigger that registers a live-rule targeting bar over the creatures
// its controller has (OldD092CreaturesYouControlCantBeTargetedThisTurn): not
// hexproof, so it holds against every ability the opponents control, triggered
// ones too, and it covers a creature that enters later in the turn (CR 611.2c).
// The trigger is the Amulet's, so "you" is its controller; a spell an opponent
// cast earlier is unaffected. Casting a second spell registers the bar again,
// which changes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "55e21534-ec3e-46e1-8faf-59f0c3d48128",
		Name:         "Veilstone Amulet",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(nil, "Veilstone Amulet — creatures you control can't be the targets of spells or abilities your opponents control this turn",
				effects.OldD092CreaturesYouControlCantBeTargetedThisTurn("Veilstone Amulet — can't be the targets of spells or abilities your opponents control")),
		},
	})
}
