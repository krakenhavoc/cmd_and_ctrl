package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Innovative Metatect — Creature — Phyrexian Artificer {W}{U}, 1/3
// (Alchemy: Phyrexia: All Will Be One, S82 GAP7 batch f110, #6479):
//
//	"Whenever one or more artifact creatures you control deal combat damage
//	 to a player, seek a nonland card with mana value 2 or less."
//
// One trigger per player the artifact creatures connect with in a damage
// step (CR 603.2c); the seek (seek.go, seam S7-03) takes one nonland card
// with mana value 2 or less at random.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "cc6b95d1-2a08-44d4-850c-e748fed413e8",
		Name:         "Innovative Metatect",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Triggered: []game.TriggeredAbility{
			effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(effects.And(effects.Creature(), effects.Artifact()),
				"Innovative Metatect — seek a nonland card with mana value 2 or less",
				effects.Do(effects.Seek{N: 1, Match: effects.S82F110NonlandMVAtMost(2)})),
		},
	})
}
