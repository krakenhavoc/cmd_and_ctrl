package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Rain of Gore — Enchantment {B}{R} (Dissension, S82 gap batch d074, #5598):
//
//	"If a spell or ability would cause its controller to gain life, that
//	 player loses that much life instead."
//
// Plague Drone's CR 614 replacement on the life a player would GAIN
// (LifeGainBecomes), turned negative, but for every player whose gain is caused
// by their own spell or ability rather than only an opponent's: the gain
// applies only when the player gaining is the controller of the spell or
// ability that causes it (Game.LifeCauseControllerForEffect: the resolving
// item's controller, or the controller of the source card). "Target player
// gains 3 life" cast on an opponent is the opponent's gain caused by the
// caster, so it is untouched; a gain that is its own controller's is a loss
// instead, and anything that watches life loss sees it. Lifelink is an ability
// of its source, so the credit it gives its controller is turned into a loss
// too (CR 702.15b).
//
// No simplification.
func init() {
	repl := effects.LifeGainBecomes{
		Amount: func(n int) int { return -n },
		Scope:  effects.LifeGainByAnyone,
		Label:  "Rain of Gore: that player loses that much life instead",
	}.Build()
	gain := repl.AppliesTo
	repl.AppliesTo = func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
		return gain(ev, g, src) && g.LifeCauseControllerForEffect(ev.Source) == ev.LifePlayer
	}
	effects.Register(effects.Spec{
		OracleID:     "d12b4b66-9453-4494-9547-c737f48277ed",
		Name:         "Rain of Gore",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{repl},
	})
}
