package cardsv

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Valiant Farewell — Instant {1}{W} (Alchemy: Baldur's Gate, S82 GAP7
// f114, #6479):
//
//	"Target creature you control gets +2/+0 until end of turn. When that
//	 creature leaves the battlefield this turn, you get a boon with "When
//	 you cast your next creature spell, it perpetually gets +2/+0."
//	 Draw a card."
//
// The +2/+0 is an ordinary until-end-of-turn pump. The "when that
// creature leaves" is a delayed trigger made as the spell resolves (CR
// 603.7), watching that creature for the rest of the turn; when it
// triggers you get the boon (EmblemSpec{Boon: true}), whose one trigger
// gives your next creature spell a perpetual +2/+0 (S7-04) and is then
// gone. The draw happens only if the spell resolves (an illegal target
// fizzles the whole spell, CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7a09b886-bdfe-4951-9a9a-ec03be409eea",
		Name:         "Valiant Farewell",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		Purpose:      effects.WithAnswers(valiantFarewellPurpose(), game.AnswerPump),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			t, ok := ctx.ClauseTarget(0)
			if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) {
				return nil
			}
			if err := (effects.BoostUntilEOT{Target: t.ID, Power: 2, Label: "Valiant Farewell — +2/+0"}).Apply(ctx); err != nil {
				return err
			}
			effects.Gap7F114ValiantFarewellLeaves(ctx, t.ID)
			return effects.DrawCards{N: 1}.Apply(ctx)
		},
		Emblem: &effects.EmblemSpec{
			Label: "Valiant Farewell boon",
			Text:  "When you cast your next creature spell, it perpetually gets +2/+0.",
			Boon:  true,
			Triggered: []game.TriggeredAbility{
				effects.BoonCreatureSpellPerpetualPT("Valiant Farewell boon — that creature perpetually gets +2/+0", 2, 0, false),
			},
		},
	})
}

// valiantFarewellPurpose is the +2/+0 on the target until end of turn and
// the card drawn.
func valiantFarewellPurpose() game.Purpose {
	p := effects.ForTargets(effects.BenefitUntilEOT(0, 2, 0))
	p.Draws = 1
	return p
}
