package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Banescale Serpent — Creature — Serpent {3}{U}{R}, 5/5 (Alchemy: Edge of
// Eternities, S82 GAP7 f095, #6479):
//
//	"Vigilance
//	 Haste
//	 Protection from instants
//	 As this creature enters, for each opponent, note the most prevalent
//	 creature type in their library.
//	 This creature has protection from each of the noted creature types."
//
// The noting is an as-enters hook (CR 614.12, off the stack, no response):
// each opponent's library is read as the creature enters, types tied for most
// prevalent are settled by the keyed random stream, and the distinct types are
// recorded on the permanent (its named-tribe slot, comma-joined). The static
// grants protection from creatures of each noted type (CR 702.16).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "37393857-a3a0-4d34-90a9-aba3c7c066b3",
		Name:            "Banescale Serpent",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"vigilance", "haste", "protection from instants"},
		AsEnters:        effects.OldF095SerpentNotesTypes,
		Static:          []game.StaticAbility{effects.OldF095SerpentProtection()},
	})
}
