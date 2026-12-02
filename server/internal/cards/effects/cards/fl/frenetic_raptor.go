package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Frenetic Raptor — Creature — Dinosaur Beast {5}{R}, 6/6 (Legions, S82 OLD gap
// batch d033, #5609):
//
//	"Beasts can't block."
//
// One block rule (CR 509.1b): every Beast on the battlefield, whoever controls
// it and the Raptor itself included (it is a Beast), is refused as a blocker
// against every attacker. Read from effective characteristics when the block is
// declared, so a changeling or a creature made a Beast is covered.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4b875669-f5c4-4f52-95be-ac52b0e33ce1",
		Name:         "Frenetic Raptor",
		Completeness: effects.CompletenessFull,
		BlockRules: []game.BlockRule{
			effects.CantBlockAttackers(effects.OnMatching(effects.OfCreatureType("Beast")), effects.OnMatching(effects.Creature()), "Frenetic Raptor: Beasts can't block"),
		},
	})
}
