package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blessed Orator — Creature — Human Cleric {3}{W}, 1/4 (Odyssey, S82 gap batch
// d010, #5613):
//
//	"Other creatures you control get +0/+1."
//
// Veteran Armorer's lord, with no creature type named: a layer 7c bonus to every
// other creature its controller has.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c0856fea-cbdc-427b-ae00-bfd9311f284f",
		Name:         "Blessed Orator",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{effects.TribalAnthem(effects.TribeFilter{Others: true, YoursOnly: true}, 0, 1)},
	})
}
