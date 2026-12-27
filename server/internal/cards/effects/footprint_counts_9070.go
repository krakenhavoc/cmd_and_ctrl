package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// footprint_counts_9070.go — triggered closures whose amount is a count of
// the board or of opponents, from #9070, as Do steps that declare their
// footprints. Each does what the closure it replaces did. The token rows
// are CreateTokensForEach's and the draws DrawForEach's.

// GainLifeForEach is "you gain 1 life for each <thing on the battlefield>"
// (Mastery of the Unseen, Wingmate Roc), counted as the item resolves:
// CreateTokensForEach's contract for Count. None gains nothing.
//
// Its footprint is a read of the board, then a gain of an amount the check
// does not know.
type GainLifeForEach struct {
	// Name says what it counts, for a reader of the card file.
	Name  string
	Count func(ctx *Context) int
}

func (s GainLifeForEach) Apply(ctx *Context) error {
	if s.Count == nil {
		return nil
	}
	return GainLife{Amount: s.Count(ctx)}.Apply(ctx)
}

func (s GainLifeForEach) footprints() ([]game.FootprintStep, bool) {
	if s.Count == nil {
		return nil, false
	}
	return []game.FootprintStep{CondStep(game.FootprintCondBoard, 0), {Kind: game.FootprintGainLife}}, true
}

// GainLifeForEachCreatureYouControl is "you gain 1 life for each creature
// you control".
func GainLifeForEachCreatureYouControl() GainLifeForEach {
	return GainLifeForEach{Name: "creature you control", Count: func(ctx *Context) int {
		return B14CreaturesControlled(ctx.Game, ctx.Controller())
	}}
}

// OpponentCount is how many opponents the item's controller has, for a
// CreateTokensForEach that reads game.FootprintCondOpponents.
func OpponentCount(ctx *Context) int { return len(ctx.Opponents()) }

// DrawAndLoseLifeForEachOfTypeYouControl is "you draw X cards and you lose X
// life, where X is the number of <Subtype>s you control" (Champion of
// Dusk). X is counted once, before the draw: every permanent with the
// subtype, not only creatures, as the source's text names it (CR 612.2,
// #3984).
//
// Its footprint is a read of the board, then a draw and a loss of that many
// (game.FootprintStep.AmountFromBoard).
type DrawAndLoseLifeForEachOfTypeYouControl struct{ Subtype string }

func (s DrawAndLoseLifeForEachOfTypeYouControl) Apply(ctx *Context) error {
	g, item := ctx.Game, ctx.Item
	if item == nil {
		return nil
	}
	word := g.TextReaderForEffect(item).TextSubtype(s.Subtype)
	x := CountControlled(g, item.Controller, func(c game.Card) bool { return c.HasSubtype(word) })
	if x <= 0 {
		return nil
	}
	if err := (DrawCards{N: x}).Apply(ctx); err != nil {
		return err
	}
	return g.ChangePlayerLifeForEffect(item.SourceCardID, item.Controller, -x)
}

func (s DrawAndLoseLifeForEachOfTypeYouControl) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		CondStep(game.FootprintCondBoard, 0),
		{Kind: game.FootprintDraw, AmountFromBoard: true, Subtype: s.Subtype},
		{Kind: game.FootprintLoseLife, AmountFromBoard: true, Subtype: s.Subtype},
	}, s.Subtype != ""
}

// DrainForEachOfTypeYouControl is "each opponent loses life equal to the
// number of <Subtype>s you control. You gain life equal to the life lost
// this way" (Malakir Bloodwitch). The word is read off the source card
// where it is now, as the row always read it.
//
// Its footprint is a read of the board, then DrainEachOpponentGainTheTotal's
// steps with the loss counted (game.FootprintStep.AmountFromBoard).
type DrainForEachOfTypeYouControl struct{ Subtype string }

func (s DrainForEachOfTypeYouControl) Apply(ctx *Context) error {
	word := s.Subtype
	if src, ok := ctx.Game.LookupCardForEffect(ctx.Source()); ok {
		word = src.TextSubtype(s.Subtype)
	}
	return B21DrainEachOpponentAndGainTheTotal(ctx.Game, ctx.Item,
		CountControlled(ctx.Game, ctx.Controller(), func(c game.Card) bool { return c.HasSubtype(word) }))
}

func (s DrainForEachOfTypeYouControl) footprints() ([]game.FootprintStep, bool) {
	return []game.FootprintStep{
		CondStep(game.FootprintCondBoard, 0),
		{Kind: game.FootprintLoseLifeEachOpponent, AmountFromBoard: true, Subtype: s.Subtype},
		{Kind: game.FootprintGainLife},
	}, s.Subtype != ""
}

// CounterOnEachAngelYouControl is RfCreatureCPutCounterOnEachAngel as a
// declared step (Lyra, Archangel of Dawn). It places the counters one by one
// without waiting for a CR 616 prompt over an earlier one, where
// CounterOnEachOfTypeYouControl chains them; the footprint is the same.
type CounterOnEachAngelYouControl struct{}

func (CounterOnEachAngelYouControl) Apply(ctx *Context) error {
	return RfCreatureCPutCounterOnEachAngel(ctx.Game, ctx.Item)
}

func (CounterOnEachAngelYouControl) Footprint() (game.FootprintStep, bool) {
	return CounterOnEachOfTypeYouControl{Subtype: "Angel"}.Footprint()
}
