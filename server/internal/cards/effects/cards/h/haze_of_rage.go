package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Haze of Rage — Sorcery {1}{R} (Future Sight, S82, #5594):
//
//	"Buyback {2}
//	 Creatures you control get +1/+0 until end of turn.
//	 Storm"
//
// Banners Raised' team pump, with the shared buyback optional cost and the
// storm trigger (Grapeshot's): the copies are made when it is cast, each pumping
// the creatures its controller has as it resolves (CR 702.40a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "f17d0fb8-c157-43b8-be26-f5ba4c6aed14",
		Name:          "Haze of Rage",
		Completeness:  effects.CompletenessFull,
		Purpose:       game.Purpose{Answers: game.AnswerPump},
		OptionalCosts: []game.AdditionalCost{effects.Buyback("{2}")},
		Triggered:     []game.TriggeredAbility{effects.Storm()},
		OnResolve:     effects.CreaturesYouControlGetUntilEOT(1, 0, "Haze of Rage — creatures you control get +1/+0"),
	})
}
