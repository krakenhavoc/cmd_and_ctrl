package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rock Hydra — Creature — Hydra {X}{R}{R}, 0/0 (Limited Edition Alpha, S82
// OLD batch 905, #5642):
//
//	"This creature enters with X +1/+1 counters on it.
//	 For each 1 damage that would be dealt to this creature, if it has a
//	 +1/+1 counter on it, remove a +1/+1 counter from it and prevent that 1
//	 damage.
//	 {R}: Prevent the next 1 damage that would be dealt to this creature
//	 this turn.
//	 {R}{R}{R}: Put a +1/+1 counter on this creature. Activate only during
//	 your upkeep."
//
// X counters from the cast (Krakilin's row). The second ability is a
// prevention static whose budget is its own +1/+1 counters, one removed
// for each 1 damage it prevents (PreventEachDamageToThisSpendingCounters,
// CR 615.1a): 3 damage to a Hydra with two counters removes both and deals
// 1. Several sources' damage at once (blocked by two creatures) shares the
// counters, and when it is more than they cover, the Hydra's controller
// chooses which damage they prevent (CR 615.7). Damage that can't be
// prevented is dealt in full and removes no counter (CR 615.12). The {R}
// shield is Ordruun Commando's charged shield (CR 615.7); the controller
// orders it against the static when both apply (CR 616.1).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:                   "aff84707-f5f8-4f53-869e-feec78da8d8d",
		Name:                       "Rock Hydra",
		Completeness:               effects.CompletenessFull,
		XMatters:                   true,
		EntersWithCountersFromCast: []game.EntryCountersFromCast{effects.XCounters(game.CounterPlusOne)},
		Replacements: []game.ReplacementEffect{
			effects.PreventEachDamageToThisSpendingCounters(game.CounterPlusOne,
				"Rock Hydra — remove a +1/+1 counter to prevent each 1 damage",
				"Each 1 damage to this creature removes a +1/+1 counter instead, while it has one."),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{R}: Prevent the next 1 damage that would be dealt to this creature this turn.",
				Purpose: game.Purpose{Answers: game.AnswerPrevent},
				Cost:    effects.ManaCost("{R}"),
				Effect: func(g *game.Game, item *game.StackItem) error {
					if !effects.SourceIsStillThisPermanent(g, item) {
						return nil
					}
					return effects.PreventNextDamage{Target: item.SourceCardID, Amount: 1,
						Label: "Rock Hydra: prevent the next 1 damage"}.Apply(effects.NewContext(g, item))
				},
			},
			{
				Label:     "{R}{R}{R}: Put a +1/+1 counter on this creature. Activate only during your upkeep.",
				Purpose:   game.Purpose{Answers: game.AnswerValue},
				Cost:      effects.ManaCost("{R}{R}{R}"),
				Condition: effects.DuringYourUpkeep(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					return effects.AddCounter{Target: item.SourceCardID, Kind: game.CounterPlusOne, N: 1}.Apply(effects.NewContext(g, item))
				},
			},
		},
	})
}
