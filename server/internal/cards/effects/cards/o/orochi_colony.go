package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Orochi Colony — Plane — Kamigawa (March of the Machine Commander, S82
// gap7 f003, #6479):
//
//	"Whenever a creature you control deals combat damage to a player, you
//	 may search your library for a basic land card, put it onto the
//	 battlefield tapped, then shuffle.
//	 Whenever chaos ensues, target creature can't be blocked this turn."
//
// A plane (ADR 0216 §6), "you" being the planar controller (CR 901.6). The
// first is one trigger per creature and per player it hit (CR 603.2c),
// Coastal Piracy's shape; its "you may" is asked as it resolves (CR 603.5).
// The chaos ability (CR 311.7) targets any creature, any player's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6e008fdc-48f2-40ef-95bd-80d014535ca3",
		Name:         "Orochi Colony",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Lands: 1},
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventDealDamage, effects.GapB63CreatureYouControlDealtCombatDamageToAPlayer,
				"Orochi Colony — search your library for a basic land card, put it onto the battlefield tapped, then shuffle",
				effects.Cmdr2B15SearchBasicLand("Orochi Colony — search for a basic land card", true)),
				"Orochi Colony — search your library for a basic land card?"),
			effects.Targeting(effects.WheneverChaosEnsues("Orochi Colony — target creature can't be blocked this turn",
				effects.TargetCantBeBlockedThisTurn("Orochi Colony")), effects.TargetCreature("target creature")),
		},
	})
}
