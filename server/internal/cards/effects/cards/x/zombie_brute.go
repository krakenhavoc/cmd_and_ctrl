package cardsx

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Zombie Brute — Creature — Zombie {6}{B}, 5/4 (Legions, #5609):
//
//	"Amplify 1 (As this creature enters, put a +1/+1 counter on it for each
//	 Zombie card you reveal in your hand.)
//	 Trample"
//
// Kilnmouth Dragon's amplify (CR 702.38a) at 1 for Zombie cards; trample is a
// printed keyword.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "377177f3-65e5-4909-bf12-48a473b1861d",
		Name:            "Zombie Brute",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"trample"},
		Replacements:    []game.ReplacementEffect{effects.Amplify("Zombie Brute", 1, "Zombie")},
	})
}
