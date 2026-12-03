package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mentor of Evos Isle — Creature — Bird Wizard {2}{U}, 2/1 (Alchemy: Jumpstart 2021, S82 GAP7
// f116, #6479):
//
//	"Flying
//	 When this creature enters the battlefield, choose a creature card in your
//	 hand. It perpetually gains flying."
//
// A choice, not a target: the controller picks one creature card in their
// hand as the ability resolves, and the pick stays hidden. The keyword is
// the card's own from then on (Card.PerpetualKeywords, ADR 0099 amendment
// 2026-11-24), so it has flying when it is cast later. A hand with no creature
// card asks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "c64f0dd6-50cc-48fa-a6bc-9153638632dc",
		Name:            "Mentor of Evos Isle",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7F116WhenThisEntersChooseCreatureGainsKeyword("Mentor of Evos Isle", "choose-cards/gap7-f116-mentor-of-evos-isle-flying", "flying"),
		},
	})
}
