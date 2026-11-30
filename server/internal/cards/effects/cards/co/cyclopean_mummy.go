package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cyclopean Mummy — Creature — Zombie {1}{B}, 2/1 (Legends, S82 OLD batch 882, #5639):
//
//	"When this creature dies, exile it."
//
// The dies trigger exiles the card that died, while it is still that object in
// its owner's graveyard: a Mummy that has already left (reanimated or exiled in
// response) is not touched (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f5f2c98c-dd89-4b60-83e5-07f5fdc699ef",
		Name:         "Cyclopean Mummy",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisDies("Cyclopean Mummy — exile it", effects.OldB882ExileThisWhenItDies),
		},
	})
}
