package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Brave Meadowguard — Creature — Mouse Soldier {1}{R}, 1/1 (Year of the
// Bloomburrow, Arena Alchemy; #6479):
//
//	"When Brave Meadowguard enters, conjure a card named Might of the Meek into
//	 your hand.
//	 Valiant — Whenever Brave Meadowguard becomes the target of a spell or
//	 ability you control for the first time each turn, put a +1/+1 counter on
//	 it."
//
// Two printed triggers, two rows; the valiant row is the shared one
// (valiant.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d42922ba-73e2-459d-8d4e-02ca5759b108",
		Name:         "Brave Meadowguard",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Brave Meadowguard — conjure a card named Might of the Meek into your hand",
				effects.Do(effects.CheckConjure("Brave Meadowguard", effects.Conjure{Names: []string{"Might of the Meek"}, Zone: game.ZoneHand}))),
			effects.Valiant("Brave Meadowguard — Valiant: put a +1/+1 counter on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterPlusOne, N: 1})),
		},
	})
}
