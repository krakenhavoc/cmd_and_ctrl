package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Success! — Instant {W} (Unstable, #6479 f155):
//
//	"Target creature gets +2/+2 until end of turn. If it's a host or has
//	 augment, it gains lifelink until end of turn."
//
// "Has augment" is an augment card or a creature combined with one; the
// condition is read as the spell resolves, so a creature that has left or
// become illegal gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d877800d-75a2-46b3-a3e4-008ea70c9543",
		Name:         "Success!",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 2, 2)), game.AnswerPump|game.AnswerCombatGrant),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.BoostUntilEOT{Target: id, Power: 2, Toughness: 2, Label: "Success! — +2/+2 until end of turn"}).Apply(ctx); err != nil {
				return err
			}
			c, ok := ctx.Game.LookupCardForEffect(id)
			if !ok || !effects.F155HostOrHasAugment(c) {
				return nil
			}
			return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"lifelink"}, Label: "Success! — lifelink until end of turn"}.Apply(ctx)
		},
	})
}
