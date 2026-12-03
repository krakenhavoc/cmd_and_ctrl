package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Genasi Rabble-Rouser — Creature — Elemental Shaman {1}{R}, 1/3 (Alchemy
// Horizons: Baldur's Gate; S82 GAP7 batch f190, #6479):
//
//	"Double team (When this creature attacks, conjure a duplicate into your
//	 hand, then both of them perpetually lose double team.)
//	 {1}{R}: Creatures you control named Genasi Rabble-Rouser get +1/+0
//	 until end of turn."
//
// Double team is the engine keyword (S7-15, game/double_team.go). The pump
// is Genasi Enforcers' row: the creatures you control with the name as it
// resolves (CR 611.2c), so a duplicate cast later the same turn is not
// pumped by an earlier activation.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "6911fbc7-03d7-4aaf-a68e-83b9d04726f9",
		Name:            "Genasi Rabble-Rouser",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Activated:       []effects.ActivatedAbility{effects.NamedCreaturesYouControlPumpRow("Genasi Rabble-Rouser", "{1}{R}", 1)},
	})
}
