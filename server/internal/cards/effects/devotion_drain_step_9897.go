package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// DrainEachOpponentForDevotion is "each opponent loses X life, where X is
// your devotion to <colour>. You gain life equal to the life lost this way"
// (Gray Merchant of Asphodel, #9897): DrainEachOpponentGainTheTotal with X
// counted as it resolves (CR 700.5), off the colour word as the source's
// text says it. Its footprint is each opponent's loss, a
// FootprintLoseLifeEachOpponent step with AmountFromDevotion, then the
// controller's gain, the shape DrainEachOpponentGainTheTotal declares.
type DrainEachOpponentForDevotion struct {
	Color string
}

func (s DrainEachOpponentForDevotion) Apply(ctx *Context) error {
	return B21DrainEachOpponentAndGainTheTotal(ctx.Game, ctx.Item, DevotionTo(ctx.Game, ctx.Controller(), ctx.TextColor(s.Color)))
}

func (s DrainEachOpponentForDevotion) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		{Kind: game.FootprintLoseLifeEachOpponent, AmountFromDevotion: s.Color},
		{Kind: game.FootprintGainLife},
	}, s.Color != ""
}
