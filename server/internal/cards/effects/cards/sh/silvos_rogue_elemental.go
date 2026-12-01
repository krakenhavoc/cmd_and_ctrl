package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Silvos, Rogue Elemental — Legendary Creature — Elemental {3}{G}{G}{G}, 8/5
// (Eternal Masters, S82 gap batch c011, #5542):
//
//	"Trample
//	 {G}: Regenerate Silvos."
//
// The regeneration shield is the shared row (RegenerateThisRow): one shield on
// Silvos per activation (CR 701.19a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "665b8bbf-c30b-4875-a5c2-fc3b9767ecac",
		Name:            "Silvos, Rogue Elemental",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Activated:       []effects.ActivatedAbility{effects.RegenerateThisRow("{G}")},
	})
}
