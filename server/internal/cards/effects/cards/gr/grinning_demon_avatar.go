package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Grinning Demon Avatar — Vanguard (MTGO Vanguard, hand -1, life -2):
//
//	"Whenever a nontoken creature you control dies, target opponent
//	 discards a card."
//
// A triggered ability of a vanguard, which triggers from its owner's
// command zone (CR 902.7, ADR 0232). The opponent chooses the card
// (CR 701.9b). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bf896f7e-2708-4276-a845-c61d84bc5f1e",
		Name:         "Grinning Demon Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WatchingCreaturesLeave(effects.TriggerWithPurpose(effects.Targeting(effects.On(game.EventLTB, effects.ANontokenCreatureYouControlDied,
				"Grinning Demon Avatar — target opponent discards a card", effects.TargetOpponentDiscards(1)),
				effects.TargetPlayer("target opponent", effects.Opponent())), game.Purpose{DeathPayoff: true})),
		},
	})
}
