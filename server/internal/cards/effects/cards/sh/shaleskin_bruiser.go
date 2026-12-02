package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shaleskin Bruiser — Creature — Beast {6}{R}, 4/4 (Onslaught, S82, #5610):
//
//	"Trample
//	 Whenever this creature attacks, it gets +3/+0 until end of turn for each
//	 other attacking Beast."
//
// Aurochs' attack trigger with Beasts and +3: the attacking Beasts other than
// the Bruiser, whoever controls them, counted as the trigger resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "b90e370a-5080-485e-a957-93d5f60e6cdb",
		Name:            "Shaleskin Bruiser",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventAttack, effects.ThisAttacked,
				"Shaleskin Bruiser — +3/+0 until end of turn for each other attacking Beast",
				effects.PumpPerOtherAttackingOfType("Beast", 3, "Shaleskin Bruiser — +3/+0 for each other attacking Beast")),
		},
	})
}
