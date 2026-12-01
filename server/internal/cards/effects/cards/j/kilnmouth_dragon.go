package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kilnmouth Dragon — Creature — Dragon {5}{R}{R}, 5/5 (Archenemy, S82 OLD gap
// batch c020, #5580):
//
//	"Amplify 3 (As this creature enters, put three +1/+1 counters on it for each
//	 Dragon card you reveal in your hand.)
//	 Flying
//	 {T}: This creature deals damage equal to the number of +1/+1 counters on it
//	 to any target."
//
// Amplify is an as-enters reveal of any number of Dragon cards from your hand
// (CR 702.38a, Amplify), which puts three counters on the entry for each. The
// tap ability is Triskelion's ping sized by the counters, read as the ability
// resolves from the Dragon as it last existed (CR 608.2h), so a Dragon that has
// since left still deals it. It has {T} in its cost, so summoning sickness
// applies (CR 302.6). No counters, no damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "5cb73cd3-2cd2-45e2-a593-a498a73b2cf5",
		Name:            "Kilnmouth Dragon",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Replacements:    []game.ReplacementEffect{effects.Amplify("Kilnmouth Dragon", 3, "Dragon")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: This creature deals damage equal to the number of +1/+1 counters on it to any target.",
			Cost:    effects.TapCost(),
			Targets: effects.TargetAny(),
			Effect:  effects.SourceCountersDamageToTarget,
		}},
	})
}
