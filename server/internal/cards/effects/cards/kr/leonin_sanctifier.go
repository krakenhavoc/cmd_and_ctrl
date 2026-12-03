package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Leonin Sanctifier — Creature — Cat Cleric {1}{W}, 2/1 (Alchemy: Jumpstart 2021, S82 GAP7
// f116, #6479):
//
//	"Lifelink
//	 When Leonin Sanctifier enters the battlefield, choose a creature card in your
//	 hand. It perpetually gains lifelink."
//
// A choice, not a target: the controller picks one creature card in their
// hand as the ability resolves, and the pick stays hidden. The keyword is
// the card's own from then on (Card.PerpetualKeywords, ADR 0099 amendment
// 2026-11-24), so it has lifelink when it is cast later. A hand with no creature
// card asks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4387b6b4-661f-4a4b-adc9-8493b7c2a4e7",
		Name:            "Leonin Sanctifier",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"lifelink"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7F116WhenThisEntersChooseCreatureGainsKeyword("Leonin Sanctifier", "choose-cards/gap7-f116-leonin-sanctifier-lifelink", "lifelink"),
		},
	})
}
