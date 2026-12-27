package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Crystal Rod — Artifact {1} (Eighth Edition, S82 OLD batch 609, #5607):
//
//	"Whenever a player casts a blue spell, you may pay {1}. If you do, you gain
//	 1 life."
//
// Any player's blue spell triggers it, its controller's included
// (Iron Star's trigger); the {1} is asked as the trigger
// resolves and the life is gained only if it is paid.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e68bc048-1009-46a5-97d6-ec77a18067da",
		Name:         "Crystal Rod",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.TmcB8APlayerCast(effects.OfColor("U")), "Crystal Rod — you may pay {1}: gain 1 life",
				effects.Do(effects.MayPay{Cost: "{1}", Question: "Crystal Rod — pay {1} to gain 1 life?", Then: crystalRodPaid})),
		},
	})
}

var crystalRodPaid = effects.MayPayStep("pay-unless/s82-old-b609-crystal-rod-life", effects.GainLife{Amount: 1})
