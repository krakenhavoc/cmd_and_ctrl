package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Pools of Becoming — Plane — Bolas's Meditation Realm (Planechase
// Anthology, S82 GAP8 seam S8-07, #6479):
//
//	"At the beginning of your end step, put the cards in your hand on the
//	 bottom of your library in any order, then draw that many cards.
//	 Whenever chaos ensues, reveal the top three cards of your planar deck.
//	 Each of the revealed cards' chaos abilities triggers. Then put the
//	 revealed cards on the bottom of your planar deck in any order."
//
// A plane (ADR 0216 §6). The end-step ability is Mindmoil's resolution for
// the planar controller on their end step. The chaos ability reveals the top
// three planar cards and makes chaos ensue for each revealed plane (CR
// 311.7's last case: a phenomenon has no chaos ability); those abilities
// trigger from the planar deck under the planar controller and go on the
// stack once this one has resolved, after the revealed cards have gone to
// the bottom in the order the planar controller picks.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f133e42a-2962-4781-b413-ce2127f17c26",
		Name:         "Pools of Becoming",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 1},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Pools of Becoming — put your hand on the bottom of your library in any order, then draw that many cards",
				effects.OldB579HandToBottomThenDraw("Pools of Becoming")),
			effects.WheneverChaosEnsues("Pools of Becoming — reveal the top three cards of your planar deck; each revealed card's chaos ability triggers",
				effects.RevealTopPlanarCardsEachChaosTriggersThenBottom(3)),
		},
	})
}
