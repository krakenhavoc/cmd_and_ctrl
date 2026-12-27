package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gravpack Monoist — Creature — Human Scout {2}{B}, 2/1 (Edge of
// Eternities, #4461):
//
//	"Flying
//	 When this creature dies, create a tapped 2/2 colorless Robot
//	 artifact creature token."
//
// Beamsaw Prospector's dies trigger making Melded Moxite's Robot through
// CreateTokenAdvanced: the token enters tapped, under the control of the
// Monoist's controller as it last existed (CR 603.10a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "9c009b3f-6580-4ab8-84e8-d4cf7a456a02",
		Name:            "Gravpack Monoist",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			// #8834: the Robot it leaves, declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Gravpack Monoist — create a tapped 2/2 colorless Robot artifact creature token",
				effects.Do(effects.CreateTokenAdvanced{Spec: effects.Token(effects.TokenCard("2/2 colorless Robot artifact")).EntersTapped(), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2}),
		},
	})
}
