package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Stonehide Ancient // Warning Tremor — Creature — Dragon {3}{G}{U}{R}, 6/6 //
// Sorcery — Omen {2}{R} (Alchemy: Tarkir, S82 GAP7 f100, #6479):
//
//	Stonehide Ancient: "Flying, vigilance
//	 When this creature enters, return all non-Dragon creatures to their
//	 owners' hands."
//	Warning Tremor: "Warning Tremor deals 2 damage to any target.
//	 The next Dragon spell you cast costs {2} less to cast."
//	 (Then shuffle this card into its owner's library.)
//
// An omen card (CR 720, #5175): the permanent under the bare oracle ID and the
// Omen half under "#1"; the engine does the exit shuffle. The enters trigger
// bounces every creature that is not a Dragon, whoever controls it (a bounce
// sweep, Cresting Mosasaurus' shape). The Omen's tax relief is a one-use
// promise (game.NextSpellPromise, #1852) of {2} off the next Dragon spell its
// caster casts, with no stated end.
//
// No simplification.
func init() {
	const oracle = "3fb5fe93-f61a-46bc-85ef-419ed1ea3522"
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Stonehide Ancient",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance"},
		Purpose:         game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepBounce, SparesSubtype: "Dragon"}},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Stonehide Ancient — return all non-Dragon creatures to their owners' hands",
				effects.Do(effects.BounceAllMatching{Match: effects.And(effects.Creature(), effects.Not(effects.HasSubtype("Dragon")))})),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Warning Tremor",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetAny(),
		Purpose:      effects.ForTargets(effects.DamageToTarget(0, 2)),
		OnResolve: effects.ResolveSteps(effects.DamageTheClauseTarget(0, 2), effects.Instruction(func(ctx *effects.Context) error {
			return effects.GrantNextSpellPromise{From: "Warning Tremor", NoExpiry: true,
				Promise: game.NextSpellPromise{
					Filter: game.PermissionFilter{Subtype: "Dragon"},
					Reduce: 2,
					Text:   "The next Dragon spell you cast costs {2} less to cast.",
				}}.Apply(ctx)
		})),
	})
}
