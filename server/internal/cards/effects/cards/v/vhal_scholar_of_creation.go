package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vhal, Scholar of Creation — Legendary Creature — Human Wizard {2}{G}{U}, 4/4
// (Alchemy Horizons: Baldur's Gate, S82 GAP7 f142, #6479), a specialized
// Vhal, Eager Scholar (S7-07):
//
//	"When this creature specializes, remove all study counters from it. Seek two
//	 creature cards with mana value less than or equal to the number of study
//	 counters removed this way. Put one of them onto the battlefield and shuffle
//	 the other into your library.
//	 {T}: Draw a card, then discard a card."
//
// The seek (S7-03) puts the two cards into the hand; the controller picks the one
// that enters the battlefield and the other goes back into the library, which is
// shuffled. The loot is Vhal, Eager Scholar's without the study counter.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "189a8465-ad45-43fc-a65e-728930a48524",
		Name:         "Vhal, Scholar of Creation",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tutors: 2},
		Activated:    []effects.ActivatedAbility{effects.VhalLootAbility(false)},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisSpecializes("Vhal, Scholar of Creation — remove all study counters; seek two creature cards with mana value up to that many; put one onto the battlefield and shuffle the other into your library", effects.VhalCreationSeek),
		},
	})
}
