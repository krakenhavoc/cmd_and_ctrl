package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Quick Fixer — Creature — Azra Employee {2}{B}, 2/3 (Unfinity):
//
//	"Menace
//	 Whenever this creature deals combat damage to a player, open an
//	 Attraction. (Put the top card of your Attraction deck onto the
//	 battlefield.)"
//
// Opening is the engine's (ADR 0207); a player with no Attraction deck
// opens nothing (CR 701.51a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "a4f50771-4a10-4d5d-a7c4-0e24c873a0ae",
		Name:            "Quick Fixer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B36SelfDealtCombatDamageToPlayer(ev, source, g)
			}, "Quick Fixer — open an Attraction", effects.OpenAnAttraction),
		},
	})
}
