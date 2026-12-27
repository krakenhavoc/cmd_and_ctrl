package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Archangel of Thune — Creature — Angel {3}{W}{W}, 3/4 (EDHREC rank
// 1380):
//
//	"Flying
//	 Lifelink
//	 Whenever you gain life, put a +1/+1 counter on each creature you
//	 control."
//
// The lifegain deck's finisher: every point of lifegain — its own
// lifelink included — is an anthem. The condition is Marauding
// Blight-Priest's (every lifegain path emits a positive life-change
// event on the controller, lifelink included), and the body is
// Abandoned Air Temple's: the creature set is snapshotted first so a
// creature made mid-loop by a counter-placement trigger does not
// receive one. A single lifegain event is one trigger, however much
// life it was — the printed "whenever you gain life" is per event,
// not per point. Since #8709 the body is Cathars' Crusade's declared
// CounterOnEachCreatureYouControl, the same placements, so the
// trigger-order check can compare it with the rest of its batch.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4f2d4538-dc1d-4c09-964b-b0d7c240fb7d",
		Name:            "Archangel of Thune",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouGainLife("Archangel of Thune — a +1/+1 counter on each creature you control", effects.Do(effects.CounterOnEachCreatureYouControl{N: 1})),
		},
	})
}
