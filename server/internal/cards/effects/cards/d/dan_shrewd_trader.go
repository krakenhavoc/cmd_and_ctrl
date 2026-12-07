package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dan, Shrewd Trader — Legendary Creature — Human Gamer {3}{B}, 3/4
// (Unknown Event playtest, S8-31, #6479):
//
//	"You can bargain any permanent instead of just artifacts, enchantments,
//	 and tokens.
//	 Whenever you cast a spell, if it was bargained, copy that spell. You
//	 may choose new targets for the copy."
//
// The first line widens the bargain cost itself (G2Bargain's sacrifice
// predicate, effects.Seam831CasterMayBargainAnyPermanent) for a caster who
// controls Dan, so the validator, the picker and the bot all offer every
// permanent. The trigger checks the spell's paid bargain on the stack
// (CR 603.4) and copies it, from last-known information if it has left;
// the copy may take new targets (CR 707.10c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     effects.Seam831DanShrewdTrader,
		Name:         "Dan, Shrewd Trader",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventCast, effects.Seam831YouCastABargainedSpell,
				"Dan, Shrewd Trader — copy that bargained spell", effects.Seam831CopyThatSpell),
		},
	})
}
