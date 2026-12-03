package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Reckless Ringleader — Creature — Goblin Rogue {R}, 1/1 (Alchemy: Jumpstart 2021, S82 GAP7
// f116, #6479):
//
//	"Haste
//	 When Reckless Ringleader enters the battlefield, choose a creature card in your
//	 hand. It perpetually gains haste."
//
// A choice, not a target: the controller picks one creature card in their
// hand as the ability resolves, and the pick stays hidden. The keyword is
// the card's own from then on (Card.PerpetualKeywords, ADR 0099 amendment
// 2026-11-24), so it has haste when it is cast later. A hand with no creature
// card asks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "bc9cb8d1-9bbb-4b3f-82ef-ea0cd7e44e35",
		Name:            "Reckless Ringleader",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7F116WhenThisEntersChooseCreatureGainsKeyword("Reckless Ringleader", "choose-cards/gap7-f116-reckless-ringleader-haste", "haste"),
		},
	})
}
