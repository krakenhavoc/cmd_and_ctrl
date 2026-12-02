package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Silent Specter — Creature — Specter {4}{B}{B}, 4/4 (Onslaught, S82, #5610):
//
//	"Flying
//	 Whenever this creature deals combat damage to a player, that player
//	 discards two cards.
//	 Morph {3}{B}{B}"
//
// Needle Specter's combat-damage trigger with a fixed two: the damaged player
// is the event's target and chooses the cards (CR 701.9b); a hand of fewer
// discards what it has. The face-down cast and the turn-up are the keyword's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "49e70569-b0bc-4705-927e-eb1504925210",
		Name:             "Silent Specter",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{3}{B}{B}")},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Silent Specter — that player discards two cards",
				effects.TheDamagedPlayerDiscards(2)),
		},
	})
}
