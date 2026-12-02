package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mirri the Cursed — Legendary Creature — Vampire Cat {2}{B}{B}, 3/2 (Time
// Spiral, #5595, S82 gap batch d083):
//
//	"Flying, first strike, haste
//	 Whenever Mirri deals combat damage to a creature, put a +1/+1 counter on
//	 Mirri."
//
// Printed keywords, and a trigger on combat damage dealt by Mirri to a creature
// (the Kashi-Tribe Elite condition), once per creature damaged (CR 603.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "19d6a20b-4641-4c79-ae70-ed1ad5085472",
		Name:            "Mirri the Cursed",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "first strike", "haste"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, effects.ThisDealtCombatDamageToACreature,
				"Mirri the Cursed — put a +1/+1 counter on Mirri", effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
