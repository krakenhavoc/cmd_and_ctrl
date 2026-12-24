package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aeon Chronicler — Creature — Avatar {3}{U}{U}, */* (Planar Chaos, #5537):
//
//	"Aeon Chronicler's power and toughness are each equal to the number of
//	 cards in your hand.
//	 Suspend X—{X}{3}{U}. X can't be 0.
//	 Whenever a time counter is removed from this card while it's exiled,
//	 draw a card."
//
// Maro's characteristic-defining ability (CR 604.3) over its controller's
// hand. Suspend X is effects.SuspendX: the X is chosen as the special action
// is taken (CR 107.3d), paid in the {X}, and the card is exiled with X time
// counters; X is at least 1. The draw trigger works from exile and fires once
// per time counter removed, as Watcher of Hours' surveil does, so the upkeep
// countdown draws a card each turn and the last tick draws one beside the
// free cast.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:       "a1399cb8-f22a-487e-b539-2db47b09a790",
		Name:           "Aeon Chronicler",
		Completeness:   effects.CompletenessFull,
		Purpose:        game.Purpose{SizeCounts: game.SizeCountsHand}, // #7617
		SpecialActions: []game.SpecialAction{effects.SuspendX("{X}{3}{U}")},
		Static: []game.StaticAbility{
			effects.S82OldB021CardsInHandPT("Aeon Chronicler's power and toughness are each equal to the number of cards in your hand."),
		},
		Triggered: []game.TriggeredAbility{
			effects.WheneverACounterIsRemovedFromThis(game.CounterTime,
				"Aeon Chronicler — draw a card",
				effects.Do(effects.DrawCards{N: 1}), game.ZoneExile),
		},
	})
}
