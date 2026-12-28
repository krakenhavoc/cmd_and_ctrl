package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ethrimik, Imagined Fiend — Legendary Creature — Illusion Beast {1}{W}{W},
// 4/4 (Alchemy: Duskmourn, S82 GAP7 f094, #6479):
//
//	"When Ethrimik enters, manifest dread.
//	 Other creatures you control get +1/+1.
//	 As long as you control another creature, Ethrimik can't attack or
//	 block."
//
// Benalish Marshal's anthem over the other creatures you control; the
// restriction is a layer-6 static on Ethrimik itself that holds while its
// controller controls any other creature (the manifested one counts: a
// face-down 2/2 is a creature).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7c48aa73-4576-4a21-ba0f-d5253128ee7c",
		Name:         "Ethrimik, Imagined Fiend",
		Purpose:      game.Purpose{FaceDown: 1},
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Ethrimik, Imagined Fiend — manifest dread", effects.Do(effects.ManifestDread{})),
		},
		Static: []game.StaticAbility{
			effects.B16Anthem(effects.OtherCreaturesYouControl, 1, 1),
			effects.OldF094EthrimikCantAttackOrBlock(),
		},
	})
}
