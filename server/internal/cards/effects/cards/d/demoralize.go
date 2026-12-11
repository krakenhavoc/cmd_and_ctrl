package cardsd

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Demoralize — Instant {2}{R} (Odyssey, S82 gap batch d013, #5613):
//
//	"All creatures gain menace until end of turn.
//	 Threshold — If there are seven or more cards in your graveyard, creatures
//	 can't block this turn."
//
// Gorilla War Cry's menace grant (the creatures on the battlefield as it
// resolves, CR 611.2c) and Barrage of Boulders' "creatures can't block" rider,
// which is a restriction read live for the turn (CR 509.1b). Threshold is
// checked as the spell resolves, with the spell already off the stack, so
// Demoralize itself is not yet in the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d0741810-0772-47f3-a709-4739fbf85576",
		Name:         "Demoralize",
		Purpose:      game.Purpose{Answers: game.AnswerRestrict | game.AnswerCombatGrant},
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := (effects.GrantKeywordUntilEOT{
				Match:    effects.Creature(),
				Keywords: []string{"menace"},
				Label:    "Demoralize — menace until end of turn",
			}).Apply(ctx); err != nil {
				return err
			}
			if !effects.SpellThreshold()(ctx.Game, item) {
				return nil
			}
			return effects.RestrictUntilEOT{Scope: game.ScopeCreatures, Restrictions: game.CantBlock, Label: "Demoralize — creatures can't block"}.Apply(ctx)
		},
	})
}
