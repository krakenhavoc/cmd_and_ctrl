package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Milling Runner — Legendary Creature — Cat Gamer {U/B}{U/B}{U/B}, 1/2
// (Unknown Event, #6479):
//
//	"Islandwalk, swampwalk
//	 Whenever The Milling Runner deals combat damage to a player, target
//	 player mills three cards.
//	 Ready to run (You can have two commanders if both have ready to run.)"
//
// Ready to run is a deck-construction rule read off the oracle text by
// internal/deck (commander_variants.go); in play it does nothing, as printed.
// The target is any player, chosen as the trigger goes on the stack.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c3a63315-9fa7-4742-b8dd-f7cf91781c94",
		Name:            "The Milling Runner",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"islandwalk", "swampwalk"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B36SelfDealtCombatDamageToPlayer(ev, source, g)
			}, "The Milling Runner — target player mills three cards",
				func(g *game.Game, item *game.StackItem) error { return effects.TargetPlayerMillsEffect(3)(g, item) }),
				effects.TargetPlayer("target player")),
		},
	})
}
