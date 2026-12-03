package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spawning Pod — Artifact {2}{G} (Alchemy: Phyrexia: All Will Be One, S82
// GAP7 batch f110, #6479):
//
//	"{1}, {T}, Sacrifice a creature: Seek a creature card with mana value
//	 equal to 1 plus the sacrificed creature's mana value and put that card
//	 onto the battlefield. That creature is a Phyrexian in addition to its
//	 other types. Activate only as a sorcery."
//
// See effects.S82F110SpawningPodSeek (seek.go, seam S7-03).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d6cee604-1d2d-4975-b256-da462fc2777c",
		Name:         "Spawning Pod",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        "{1}, {T}, Sacrifice a creature: Seek a creature card with mana value equal to 1 plus the sacrificed creature's mana value and put that card onto the battlefield. That creature is a Phyrexian in addition to its other types. Activate only as a sorcery.",
			Purpose:      game.Purpose{Tutors: 1},
			Cost:         effects.Plus(effects.ManaCost("{1}"), effects.TapCost(), effects.SacrificeN(1, "a creature", effects.Creature())),
			SorcerySpeed: true,
			Effect:       effects.Do(effects.Instruction(effects.S82F110SpawningPodSeek)),
		}},
	})
}
