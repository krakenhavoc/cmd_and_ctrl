package cardsco

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Cover of Winter — Snow Enchantment {2}{W} (Coldsnap, S82 #5597):
//
//	"Cumulative upkeep {S}
//	 If a creature would deal combat damage to you and/or one or more
//	 creatures you control, prevent X of that damage, where X is the number
//	 of age counters on this enchantment.
//	 {S}: Put an age counter on this enchantment."
//
// The prevention is a static with a per-source budget
// (game.ReplacementEffect.BudgetCounters, CR 615.10): X, read off the age
// counters as the damage would be dealt, is shared by one creature's
// combat damage to you and your creatures in one damage instance, not
// prevented from each recipient's share. When that creature's damage to
// them adds up to more than X, you divide X among it (the engine's
// divide_shield prompt, CR 615.7's chooser). Each creature is its own
// budget, and a first-strike step and the regular step are two instances.
// The source is read as the damage would be dealt (its last-known
// information), and the recipients are you and the creatures you control
// then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f85a157f-d7ec-4e61-97df-2ca851b6c666",
		Name:         "Cover of Winter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.CumulativeUpkeep("Cover of Winter — cumulative upkeep {S}", "{S}"),
		},
		Replacements: []game.ReplacementEffect{{
			Watches:         []game.EventKind{game.EventDealDamage},
			Prevention:      true,                     // CR 615.1a
			PreventionNames: game.PreventionNamesBoth, // CR 801.13b
			BudgetCounters:  game.CounterAge,
			AppliesTo:       coverOfWinterApplies,
			Controller:      func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID { return src.Controller },
			Label:           "Cover of Winter — prevent X of a creature's combat damage to you and your creatures",
			RowLabel:        "Prevent X of each creature's combat damage to you and your creatures, X its age counters.",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{S}: Put an age counter on this enchantment.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{S}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterAge, N: 1}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}

// coverOfWinterApplies is combat damage from a creature to Cover of
// Winter's controller or a creature they control, while X is above 0 and
// the event has a share of X left when X was divided.
func coverOfWinterApplies(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
	if src == nil || ev.Kind != game.RepEventDamage || !ev.IsCombatDamage || ev.DamageAmount <= 0 {
		return false
	}
	if src.Counters[game.CounterAge] <= 0 {
		return false
	}
	if ev.SourceLKI == nil || !slices.Contains(ev.SourceLKI.Types, "Creature") {
		return false
	}
	if ev.DamageTarget != src.Controller {
		c, ok := g.LookupCardForEffect(ev.DamageTarget)
		if !ok || !effects.OnBattlefield(g, ev.DamageTarget) || c.Controller != src.Controller || !c.IsCreature() {
			return false
		}
	}
	return g.StaticBudgetOpenToLocked(src, ev)
}
