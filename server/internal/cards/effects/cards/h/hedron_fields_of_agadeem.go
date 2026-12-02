package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Hedron Fields of Agadeem — Plane — Zendikar (March of the Machine
// Commander, S82 gap7 f001, #6479):
//
//	"Creatures with power 7 or greater can't attack or block.
//	 Whenever chaos ensues, create a 7/7 colorless Eldrazi creature token
//	 with annihilator 1. (Whenever it attacks, defending player sacrifices a
//	 permanent of their choice.)"
//
// A plane (ADR 0216 §6). The static is a CR 508.1c / 509.1b restriction on
// every creature on the battlefield, any player's, read from the command
// zone while the plane is face up (CR 901.7). The condition is the
// creature's finished power (layers and counters), which no layer-6 static
// can read, so the static records the ceiling and the engine folds it into
// CantAttack | CantBlock once every layer has run (CR 613.11,
// game/power_floor.go), as Technodrome's floor is. Like every restriction it
// is checked only as attackers and blockers are declared. The chaos ability
// (CR 311.7) makes the Eldrazi for the planar controller (CR 901.6); while
// the plane stays face up it can't attack or block either.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1f7daaf2-3206-4f52-928a-f5116b782367",
		Name:         "Hedron Fields of Agadeem",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.CreaturesWithPowerAtLeastCantAttackOrBlock(7, "Creatures with power 7 or greater can't attack or block."),
		},
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.WheneverChaosEnsues("Hedron Fields of Agadeem — create a 7/7 colorless Eldrazi creature token with annihilator 1",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("7/7 colorless Eldrazi with annihilator 1"), N: 1})),
				game.Purpose{Tokens: 1, CreatureTokens: 1}),
		},
	})
}
