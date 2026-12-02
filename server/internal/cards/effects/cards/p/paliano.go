package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Paliano — Plane — Fiora (March of the Machine Commander, S82 gap7 f003,
// #6479):
//
//	"When one or more creatures you control deal combat damage to a
//	 player, if there is no monarch, you become the monarch.
//	 Whenever chaos ensues, create a 1/1 black Assassin creature token
//	 with deathtouch and haste."
//
// A plane (ADR 0216 §6), "you" being the planar controller (CR 901.6). The
// first is one trigger per player the planar controller's creatures hit in
// a combat damage step (CR 603.2c), with an intervening "if" (CR 603.4):
// it triggers only while there is no monarch and does nothing if someone
// has become the monarch by the time it resolves, so a second instance
// from the same step does nothing. The chaos ability (CR 311.7) makes
// Queen Marchesa's Assassin.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c5f0da12-b76f-42fb-a52e-cd09535e72fb",
		Name:         "Paliano",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("there is no monarch", func(g *game.Game, _ uuid.UUID) bool { return g.Monarch == uuid.Nil },
				effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(nil,
					"Paliano — you become the monarch", effects.Do(effects.BecomeTheMonarch{}))),
			effects.WheneverChaosEnsues("Paliano — create a 1/1 black Assassin creature token with deathtouch and haste",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 black Assassin with deathtouch and haste"), N: 1})),
		},
	})
}
