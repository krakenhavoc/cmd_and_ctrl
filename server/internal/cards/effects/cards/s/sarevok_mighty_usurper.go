package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sarevok, Mighty Usurper — Legendary Creature — Human Knight {3}{B}{G}, 4/4
// (Baldur's Gate Heroes, Alchemy):
//
//	"Trample
//	 At the beginning of combat on your turn, target creature you control gains
//	 trample and gets +X/+0 until end of turn, where X is the number of creature
//	 cards in your graveyard."
//
// The target is chosen as the trigger goes on the stack; X is counted as it
// resolves (CR 608.2c), so a creature card that reached the graveyard in
// response counts. A target that is gone gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "ba2fdfb6-0a8b-440f-9582-1fa689f96720",
		Name:            "Sarevok, Mighty Usurper",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Triggered: []game.TriggeredAbility{
			effects.OldF089SarevokCombat("Sarevok, Mighty Usurper — target creature you control gains trample and gets +X/+0 until end of turn, where X is the number of creature cards in your graveyard"),
		},
	})
}
