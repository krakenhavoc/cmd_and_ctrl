package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Notorious Throng — Kindred Sorcery — Rogue {3}{U} (Morningtide, #5592):
//
//	"Prowl {5}{U} (You may cast this for its prowl cost if you dealt combat damage
//	 to a player this turn with a Rogue.)
//	 Create X 1/1 black Faerie Rogue creature tokens with flying, where X is the
//	 damage dealt to your opponents this turn. If this spell's prowl cost was paid,
//	 take an extra turn after this one."
//
// Prowl is Morsel Theft's gated alternative cost (CR 702.76a). X is every point of
// damage, combat or not, dealt to any of the caster's opponents this turn by any
// source (the turn tally's per-player damage taken), read as the spell resolves;
// the extra turn is Time Warp's, taken only when the alternative cost announced
// with the cast was prowl (CR 601.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "b1461f2a-2f12-49ae-8821-d934dddcb567",
		Name:             "Notorious Throng",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Prowl("{5}{U}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			x := 0
			for _, p := range ctx.Game.Seats {
				if p != nil && ctx.Game.IsOpponent(ctx.Controller(), p.ID) {
					x += ctx.Game.DamageTakenThisTurn(p.ID)
				}
			}
			if x > 0 {
				if err := (effects.CreateToken{Template: effects.TokenCard("1/1 black Faerie Rogue with flying"), N: x}).Apply(ctx); err != nil {
					return err
				}
			}
			if ctx.PaidAltCost("prowl") {
				return effects.TakeExtraTurn{Player: ctx.Controller(), N: 1}.Apply(ctx)
			}
			return nil
		},
	})
}
