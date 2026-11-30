package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bronze Horse — Artifact Creature — Horse {7}, 4/4 (Legends, S82 OLD batch 883, #5639):
//
//	"Trample
//	 As long as you control another creature, prevent all damage that would be
//	 dealt to this creature by spells that target it."
//
// Trample is a printed keyword. The prevention is a standing CR 615.1a
// replacement over damage to the Horse from the spell resolving now (a spell is
// where it is when it deals its damage, CR 608.2n) that names the Horse among
// its targets, and only while its controller controls another creature,
// whichever it is.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a7887b24-977d-4a40-bb30-4bf467e5dba6",
		Name:            "Bronze Horse",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Replacements:    []game.ReplacementEffect{effects.OldB883BronzeHorseGuard()},
	})
}
