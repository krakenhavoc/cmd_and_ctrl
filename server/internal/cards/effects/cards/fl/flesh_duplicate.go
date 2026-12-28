package cardsfl

import (
	"slices"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flesh Duplicate — Creature — Shapeshifter Rebel {U}{U}, 0/0:
//
//	"You may have this creature enter as a copy of any creature on the
//	 battlefield, except it has vanishing 3 if that creature doesn't have
//	 vanishing. (A permanent with vanishing 3 enters with three time counters
//	 on it. At the beginning of your upkeep, remove a time counter from it.
//	 When the last is removed, sacrifice it.)"
//
// Clone's entry copy with an except clause that grants vanishing 3 (CR 707.9a,
// Phantasmal Image's shape): vanishing's three abilities (CR 702.63a), the
// entry counters and the two triggers, are a grant bundle the copy carries by
// name, so a copy of the copy has them too: a Clone of a Flesh Duplicate enters
// with three time counters (CR 707.5, #9431). A copied creature that already
// has vanishing (any card whose upkeep trigger is the vanishing row, or another
// Flesh Duplicate copy) keeps its own and enters with its own counters, so
// nothing is added. Declining the copy leaves a 0/0 that dies as printed.
//
// No simplification.
const FleshDuplicateVanishingGrant = "flesh-duplicate/vanishing-3"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "1869eb1e-7786-4fea-8a92-2bd839de47df",
		Name:         "Flesh Duplicate",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key:       FleshDuplicateVanishingGrant,
			Text:      "Vanishing 3 (This permanent enters with three time counters on it. At the beginning of your upkeep, remove a time counter from it. When the last is removed, sacrifice it.)",
			Triggered: effects.Cmdr2B17VanishingTriggers(),
			Replacements: []game.ReplacementEffect{
				effects.B10EntersWithCounters(game.CounterTime, 3, "Vanishing 3 — enters with three time counters"),
			},
		}},
		Replacements: []game.ReplacementEffect{
			effects.EntersAsCopyOf("Flesh Duplicate", effects.AnyCreatureOnBattlefield,
				func(_ *game.ReplacementEvent, v *game.PrintedValues, _ *game.Game, _ *game.Card) {
					if !slices.Contains(v.GrantedAbilities, game.GrantKey(FleshDuplicateVanishingGrant)) &&
						!effects.S82Bns04PrintedVanishing(v) {
						v.GrantAbility(FleshDuplicateVanishingGrant)
					}
				}),
		},
	})
}
