package cardsri

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rinta, Cousin of Sitka — Legendary Creature — Human Wizard {3}{U}, 3/3 (Unknown
// Event, S82 gap7 f165, #6479):
//
//	"Playtest cards you cast cost {1} less to cast.
//	 Whenever you cast a playtest card, draw a card."
//
// A playtest card is a fact of the card's printing (game.PrintedFacts, S7-10):
// the reduction reads it from the spell's card as the cost is determined, the
// trigger from the spell as it is cast.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7e2a654e-ac0a-4ab6-9916-b0a7fde379ad",
		Name:         "Rinta, Cousin of Sitka",
		Completeness: effects.CompletenessFull,
		CostModifiers: []game.CostModifier{
			effects.CostsLess(1, "Playtest cards you cast cost {1} less to cast.", effects.YourSpell(), effects.PlaytestSpell()),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.PlaytestPrinting(), "Rinta, Cousin of Sitka — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
