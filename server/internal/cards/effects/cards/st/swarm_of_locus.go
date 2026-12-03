package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Swarm of Locus — Creature — Insect Locus {1}{B}, 1/1 (Mystery Booster 2 playtest, S82 gap7 batch
// f043, #6479):
//
//	"Flying
//	 Whenever Swarm of Locus attacks, it gets +1/+0 until end of turn for each Locus you control."
//
// Rimehorn Aurochs' attack pump counting every Locus its controller controls, itself included,
// as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fc589ca1-a523-41f5-9de8-07938c6c24dd",
		Name:            "Swarm of Locus",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, effects.ThisAttacked, "Swarm of Locus — +1/+0 until end of turn for each Locus you control",
				effects.OldF043PumpPerLocusYouControl("Swarm of Locus — +1/+0 for each Locus you control")),
		},
	})
}
