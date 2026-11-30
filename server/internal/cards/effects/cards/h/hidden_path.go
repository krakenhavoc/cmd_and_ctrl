package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Hidden Path — Enchantment {2}{G}{G}{G}{G} (The Dark, S82 OLD b863, #5638):
//
//	"Green creatures have forestwalk. (They can't be blocked as long as
//	 defending player controls a Forest.)"
//
// Zombie Master's layer 6 keyword grant (CR 613.1f) to every green creature on
// the battlefield, whoever controls it, the enchantment's own controller's
// included. "Green" and "forestwalk" are words of the card's text
// (CR 612.2); the creature's colour is read through the layers.
//
// No simplification.
func init() {
	ab := effects.KeywordGrant(func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.IsCreature() && target.HasColor(source.TextColor("G"))
	}, "forestwalk")
	ab.Label = "Green creatures have forestwalk."
	effects.Register(effects.Spec{
		OracleID:     "f1c9f5df-d36a-4e15-bae4-81190e4be477",
		Name:         "Hidden Path",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{ab},
	})
}
