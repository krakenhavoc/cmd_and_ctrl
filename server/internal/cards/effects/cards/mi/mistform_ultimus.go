package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mistform Ultimus — Legendary Creature — Illusion {3}{U}, 3/3 (Legions, S82 OLD
// gap batch d035, #5609):
//
//	"Mistform Ultimus is every creature type (even if this card isn't on the
//	 battlefield)."
//
// Changeling (CR 702.73): a characteristic-defining ability that works in every
// zone (CR 604.3), read by every tribal check, so it is a Sliver for a Sliver
// lord and a Goblin for a Goblin lord, in hand and graveyard too.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "7bf0e628-06b5-4e12-a526-a2bce08844f2",
		Name:            "Mistform Ultimus",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordChangeling},
	})
}
