package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rampaging Ferocidon — Creature — Dinosaur {2}{R}, 3/3:
//
//	"Menace
//	 Players can't gain life.
//	 Whenever another creature enters, this creature deals 1 damage to
//	 that creature's controller."
//
// Menace rides PrintedKeywords; "Players can't gain life" is ADR 0107
// §5's battlefield static (CR 119.7, #1880), its controller included.
//
// The trigger watches every player's creatures, the controller's own
// included ("another creature", not "another creature an opponent
// controls"). "That creature's controller" is read off the entering
// object's last-known information, captured when the ability triggered
// (the trigger context's snapshot), so a creature that leaves or
// changes hands in response still pings the player who controlled it
// as it entered. The ping is DamageTheEnteringCreaturesController, a Do
// step, so the trigger-order check reads it (#9992).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3e5ca524-8dd1-4f7f-a467-5210d768b8a1",
		Name:            "Rampaging Ferocidon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"menace"},
		CantGainLife:    effects.PlayersCantGainLife(),
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(
				effects.On(game.EventETB, effects.AnotherCreatureEvent, "Rampaging Ferocidon — 1 damage to that creature's controller",
					effects.Do(effects.DamageTheEnteringCreaturesController{N: 1})),
				game.Purpose{Fires: game.FiresOpponentCreatureEnters, EntererLosesLife: 1, EntererAnyPlayer: true}),
		},
	})
}
