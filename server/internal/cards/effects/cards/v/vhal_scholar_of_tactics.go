package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vhal, Scholar of Tactics — Legendary Creature — Human Wizard {2}{W}{U}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f142, #6479), a specialized
// Vhal, Eager Scholar (S7-07):
//
//	"When this creature specializes, remove all study counters from it. When you
//	 do, distribute that many +1/+1 counters among any number of target
//	 creatures.
//	 {T}: Draw a card, then discard a card."
//
// The reflexive trigger (CR 603.12) divides the counters as it goes on the stack
// (CR 601.2d / 700.2i): at least one target, each with at least one counter. The loot is Vhal, Eager Scholar's without the study counter.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "29732de3-d41d-493a-9bad-6d38e8b6ea3f",
		Name:         "Vhal, Scholar of Tactics",
		Completeness: effects.CompletenessFull,
		Activated:    []effects.ActivatedAbility{effects.VhalLootAbility(false)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Vhal, Scholar of Tactics — remove all study counters; when you do, distribute that many +1/+1 counters among any number of target creatures",
				effects.VhalWhenYouDo("Vhal, Scholar of Tactics — distribute +1/+1 counters among any number of target creatures", effects.VhalTacticsBody)),
		},
	})
}
