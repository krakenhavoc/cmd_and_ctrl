package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Vuzzle Spaceship — Artifact Creature — Construct {4}{R}{R}, 0/0 (Mystery
// Booster 2 playtest):
//
//	"Spaceship 6 (This creature enters with six +1/+1 counters. If it would
//	 be dealt damage, remove that many +1/+1 counters instead. Its abilities
//	 are active as long as it has at least that many +1/+1 counters.)
//	 Thrusters [6] → Flying
//	 Lasers [3] → Whenever Vuzzle Spaceship attacks, it deals 1 damage to
//	 any target."
//
// Spaceship 6 is its three reminder sentences: it enters with six +1/+1
// counters; damage that would be dealt to it is replaced by removing that
// many +1/+1 counters, or all it has when fewer (ReplaceDamageDealtTo: a
// CR 614.1a replacement, not a prevention, so damage that can't be
// prevented is replaced too and none is dealt); and each bracketed
// ability exists only while it has at least the bracket's number of
// +1/+1 counters, read live: flying at six or more, the attack trigger at
// three or more when the attack is declared.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e2470cf2-7640-416d-a7b6-c6c272803212",
		Name:         "Vuzzle Spaceship",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{
			effects.OldB031SelfEntersWithCounters(game.CounterPlusOne, 6),
			effects.ReplaceDamageDealtTo(effects.PreventionStatic{
				To:    effects.ToThisCreature,
				Then:  effects.RemoveThatManyCountersFromThisBody,
				Label: "Vuzzle Spaceship — remove that many +1/+1 counters instead of being dealt damage",
			}),
		},
		Static: []game.StaticAbility{{
			Label: "Thrusters [6] → Flying",
			Layer: game.Layer6Ability,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.InstanceID == source.InstanceID && source.Counters[game.CounterPlusOne] >= 6
			},
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				effects.AppendKeywordsTo(c, []string{"flying"})
			},
			Keywords: []string{"flying"},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.On(game.EventAttack, effects.AllOf(effects.ThisAttacked, vuzzleLasersOnline),
					"Lasers [3] → Vuzzle Spaceship deals 1 damage to any target",
					effects.DamageToFirstTarget(1)),
				effects.TargetAny()),
		},
	})
}

// vuzzleLasersOnline is "Lasers [3]": the ability exists while the
// Spaceship has at least three +1/+1 counters.
func vuzzleLasersOnline(_ game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
	return source.Counters[game.CounterPlusOne] >= 3
}
