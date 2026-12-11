package cardsp

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Patrician's Scorn — Instant {3}{W} (Future Sight, #5594):
//
//	"If you've cast another white spell this turn, you may cast this spell
//	 without paying its mana cost.
//	 Destroy all enchantments."
//
// A free alternative cost (CR 118.9) offered only while the caster's cast tally
// for the turn holds a white spell (Baloth Cage Trap's gate). The offer is made
// before this spell is cast, so the spell itself is never the "another" one.
// The destroy is a board wipe over every enchantment on the battlefield, any
// controller's, together (CR 701.8).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0dc9acfb-3f8b-4a34-b44c-5cc62689904b",
		Name:         "Patrician's Scorn",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(game.Purpose{Sweep: game.Sweep{Matches: game.SweepEnchantments, How: game.SweepDestroy}}, game.AnswerRemove),
		AlternativeCosts: []game.AlternativeCost{{
			Key:       "free",
			Label:     "If you've cast another white spell this turn, cast this spell without paying its mana cost",
			ManaCost:  "",
			Condition: patriciansScornCastAWhiteSpell,
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.DestroyAllMatching{Match: effects.Enchantment()}.Apply(ctx)
		},
	})
}

// patriciansScornCastAWhiteSpell is "you've cast another white spell this turn".
func patriciansScornCastAWhiteSpell(g *game.Game, controller uuid.UUID) bool {
	return g.CastTallyFor(controller).SpellsCastOfColor("W") > 0
}
