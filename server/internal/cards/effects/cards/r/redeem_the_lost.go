package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Redeem the Lost — Instant {1}{W} (Morningtide, #5592):
//
//	"Target creature you control gains protection from the color of your choice until
//	 end of turn. Clash with an opponent. If you win, return Redeem the Lost to its
//	 owner's hand. (Each clashing player reveals the top card of their library, then
//	 puts that card on their choice of the top or bottom. A player wins if their card
//	 had a greater mana value.)"
//
// Mother of Runes' colour prompt (the colour asked as the spell resolves, the one
// the creature is protected FROM, CR 702.16) with its keyed tail granting the
// protection until end of turn and then starting the clash, whose win marks the
// resolving spell so that its card goes to its owner's hand. A creature that left in
// response makes the whole spell do nothing, clash included (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3c5e269e-1baa-4b40-8e0f-1763ac85dc6b",
		Name:         "Redeem the Lost",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "protection")), game.AnswerProtect),
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			then := ctx.ItemTail(redeemTheLostChosen)
			then.Carry = []uuid.UUID{id}
			effects.ChooseColorTail(game.ColorForProtection, ctx.Game, ctx.Controller(), ctx.Source(), "Redeem the Lost — choose a color", then)
			return nil
		},
	})
}

// redeemTheLostChosen is "gains protection from the color of your choice until end
// of turn. Clash with an opponent." once the colour is known. An on-disk key.
var redeemTheLostChosen = effects.CardTail("then/redeem-the-lost-color-chosen", func(ctx *effects.Context, o game.TailOutcome) error {
	token := game.ProtectionFromColor(o.Tail.Word)
	if token != "" && len(o.Tail.Carry) > 0 {
		if err := (effects.GrantKeywordUntilEOT{Target: o.Tail.Carry[0], Keywords: []string{token}, Label: "Redeem the Lost — " + token}).Apply(ctx); err != nil {
			return err
		}
	}
	return effects.OldD060ClashThenReturnSpell(ctx)
})
