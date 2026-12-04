package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Frenetic Efreet Avatar — Vanguard (MTGO Vanguard, hand -1, life -3):
//
//	"Each permanent you control has phasing. (It phases in or out before
//	 you untap during each of your untap steps. While it's phased out,
//	 it's treated as though it doesn't exist.)
//	 At the beginning of your end step, flip a coin. If you win the flip,
//	 take an extra turn after this one."
//
// A layer-6 keyword grant and a triggered ability, both from the command
// zone (CR 902.7, ADR 0232). Phasing is CR 702.26, run by the untap step
// for every permanent with the keyword. No simplification.
func init() {
	grant := effects.KeywordGrant(func(target *game.Card, _ *game.Game, source *game.Card) bool {
		return target.Controller == source.Controller
	}, game.KeywordPhasing)
	grant.Label = "Each permanent you control has phasing."
	effects.Register(effects.Spec{
		OracleID:     "df33f381-ff74-4ef2-8396-443019590006",
		Name:         "Frenetic Efreet Avatar",
		Completeness: effects.CompletenessFull,
		Static:       []game.StaticAbility{grant},
		Triggered: []game.TriggeredAbility{
			effects.AtYourEndStep("Frenetic Efreet Avatar — flip a coin; if you win, take an extra turn", func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				g.FlipCoinForEffect(game.CoinFlipSpec{
					Flipper:  ctx.Controller(),
					Source:   ctx.Source(),
					Question: "Frenetic Efreet Avatar — call the coin flip",
					Coins:    1,
					ThenKey:  freneticEfreetAvatarFlipped,
					Asked:    game.NewAskedItem(item),
				})
				return nil
			}),
		},
	})
}

// freneticEfreetAvatarFlipped takes the extra turn on a won flip. An
// on-disk key.
var freneticEfreetAvatarFlipped = effects.CoinFlipThen("coin-flip/frenetic-efreet-avatar", func(ctx *effects.Context, r game.CoinFlipped) error {
	if len(r.Result.Won) == 0 || !r.Result.Won[0] {
		return nil
	}
	return effects.TakeExtraTurn{Player: ctx.Controller(), N: 1}.Apply(ctx)
})
