package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Snow Mercy — Snow Enchantment {2}{W}{W} (Homelands, S8-31, #6479):
//
//	"Whenever a creature deals damage to you, put a globe counter on it.
//	 {T}, {Q}, {T}, {Q}, {T}: Tap all creatures with globe counters on them."
//
// The cost is AbilityCost.TapUntapPairs: the {T} and two "{Q}, {T}" pairs,
// paid in printed order from an untapped Snow Mercy, which ends tapped
// after three tap events and two untap events. A Snow Mercy that can't
// become untapped, or carries a stun counter, can't pay it. The trigger is
// pinned to the creature that dealt the damage (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "768ae935-3a06-4317-aee4-22ccc2ab84b8",
		Name:         "Snow Mercy",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Seam831CounterOnCreatureThatDealtYouDamage("Snow Mercy — put a globe counter on that creature", "globe"),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{T}, {Q}, {T}, {Q}, {T}: Tap all creatures with globe counters on them.",
				Purpose: game.Purpose{Answers: game.AnswerRestrict},
				Cost:    game.AbilityCost{Tap: true, TapUntapPairs: 2},
				Effect:  effects.Seam831TapAllCreaturesWithCounter("globe"),
			},
		},
	})
}
