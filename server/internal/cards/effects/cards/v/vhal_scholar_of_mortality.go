package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vhal, Scholar of Mortality — Legendary Creature — Human Wizard {2}{U}{B}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f142, #6479), a specialized
// Vhal, Eager Scholar (S7-07):
//
//	"When this creature specializes, remove all study counters from it. When you
//	 do, put target creature card with mana value less than or equal to the
//	 number of study counters removed this way from a graveyard onto the
//	 battlefield under your control.
//	 {T}: Draw a card, then discard a card."
//
// "When you do" is a reflexive trigger (CR 603.12) whose target clause is built
// from the number removed. The loot is Vhal, Eager Scholar's without the study counter.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9e936885-0786-41b5-933a-d0953e751116",
		Name:         "Vhal, Scholar of Mortality",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.VhalLootAbility(false)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Vhal, Scholar of Mortality — remove all study counters; when you do, put target creature card with mana value up to that many from a graveyard onto the battlefield under your control",
				effects.VhalWhenYouDo("Vhal, Scholar of Mortality — put target creature card from a graveyard onto the battlefield under your control", effects.VhalMortalityBody)),
		},
	})
}
