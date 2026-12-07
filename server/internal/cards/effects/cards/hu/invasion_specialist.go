package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Invasion Specialist — Creature — Phyrexian Cleric {4}{B}, 5/4 (Unknown
// Event playtest, S8-31, #6479):
//
//	"Battles you control have "-3: You draw a card and lose 1 life."
//	 (Activate by removing three defense counters. You control battles you
//	 cast, even if an opponent protects them.)"
//
// The granted ability is a loyalty ability (CR 606.2: a loyalty symbol in
// its cost), so it keeps every loyalty rule (CR 606.3: the controller's
// main phase with an empty stack, once each turn per battle; CR 606.6:
// not with fewer than three counters), and its cost is paid in defense
// counters, as the reminder text says (AbilityCost.LoyaltyCounterKind).
// A battle brought to zero defense this way is put into its owner's
// graveyard by the battle's state-based action once the ability is on the
// stack, like any battle with no defense.
//
// No simplification.
func init() {
	const key = "invasion-specialist/battle-draw"
	effects.Register(effects.Spec{
		OracleID:     "118473a2-51c4-47f2-a121-fcf62784648c",
		Name:         "Invasion Specialist",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: key,
			Activated: []effects.ActivatedAbility{{
				Label:   "-3: You draw a card and lose 1 life.",
				Purpose: game.Purpose{Draws: 1},
				Cost:    invasionSpecialistCost(),
				Effect:  effects.Do(effects.DrawCards{N: 1}, effects.GainLife{Amount: -1}),
			}},
			Text: "-3: You draw a card and lose 1 life.",
		}},
		Static: []game.StaticAbility{
			effects.GrantAbilities(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsBattle() && target.Controller == source.Controller
			}, key),
		},
	})
}

// invasionSpecialistCost is the -3 paid with defense counters.
func invasionSpecialistCost() game.AbilityCost {
	c := effects.LoyaltyCost(-3)
	c.LoyaltyCounterKind = game.CounterDefense
	return c
}
