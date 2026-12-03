package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vhal, Scholar of Prophecy — Legendary Creature — Human Wizard {2}{U}{U}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f142, #6479), a specialized
// Vhal, Eager Scholar (S7-07):
//
//	"When this creature specializes, remove all study counters from it. Look at
//	 that many cards from the top of your library. Put one of those cards into
//	 your hand and the rest on the bottom of your library in a random order.
//	 {T}: Draw a card, then discard a card."
//
// With no study counters it looks at no cards. The loot is Vhal, Eager Scholar's without the study counter.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f84bcd39-243d-4531-8320-48d6258d8833",
		Name:         "Vhal, Scholar of Prophecy",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 1},
		Activated:    []effects.ActivatedAbility{effects.VhalLootAbility(false)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Vhal, Scholar of Prophecy — remove all study counters; look at that many cards from the top of your library; put one into your hand and the rest on the bottom in a random order", effects.VhalProphecyLook),
		},
	})
}
