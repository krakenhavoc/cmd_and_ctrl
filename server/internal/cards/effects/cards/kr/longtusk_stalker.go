package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Longtusk Stalker — Creature — Cat {G}, 1/1 (Alchemy: Historic Horizons,
// S82 GAP7 f116, #6479):
//
//	"Whenever this creature enters or attacks, you get {E}.
//	 Pay {E}{E}: this creature perpetually gets +1/+0. You may choose a
//	 creature card in your hand. If you do, that card perpetually gets
//	 +1/+0."
//
// The energy ability pays two {E} as a cost, then the Stalker's own card
// perpetually gets +1/+0 (S7-04) and its controller may pick one creature
// card in their hand (a choice, not a target) that gets the same change;
// they may also pick none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "8c5a08b7-7b1f-4ef4-9406-2f62b9f0c09d",
		Name:         "Longtusk Stalker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("Longtusk Stalker — you get {E}", effects.Do(effects.GetEnergy{N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Pay {E}{E}: this creature perpetually gets +1/+0. You may choose a creature card in your hand. If you do, that card perpetually gets +1/+0.",
			Cost:    effects.PayEnergy(2),
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  effects.Gap7F116LongtuskGrow,
		}},
	})
}
