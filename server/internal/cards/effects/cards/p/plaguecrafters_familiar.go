package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Plaguecrafter's Familiar — Creature — Rat {1}{B}, 1/1 (Alchemy: Jumpstart 2021, S82 GAP7
// f116, #6479):
//
//	"Deathtouch
//	 When Plaguecrafter's Familiar enters the battlefield, choose a creature card in your
//	 hand. It perpetually gains deathtouch."
//
// A choice, not a target: the controller picks one creature card in their
// hand as the ability resolves, and the pick stays hidden. The keyword is
// the card's own from then on (Card.PerpetualKeywords, ADR 0099 amendment
// 2026-11-24), so it has deathtouch when it is cast later. A hand with no creature
// card asks nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4e6747f8-abd4-4e97-a91e-17c7025a07ad",
		Name:            "Plaguecrafter's Familiar",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.Gap7F116WhenThisEntersChooseCreatureGainsKeyword("Plaguecrafter's Familiar", "choose-cards/gap7-f116-plaguecrafters-familiar-deathtouch", "deathtouch"),
		},
	})
}
