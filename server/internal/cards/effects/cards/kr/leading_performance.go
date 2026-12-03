package cardskr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Leading Performance — Sorcery {1}{W} (Unfinity, S82 f159, #6479):
//
//	"Choose two letters. Put a +1/+1 counter on each creature you control
//	 whose name begins with either of the chosen letters."
//
// Two resolution-time picks among A to Z, the second without the first
// (naming a letter twice puts nothing extra on any creature, so two
// different letters is never a weaker choice). A creature whose name begins
// with either letter gets one counter, not two. "Begins with" is CR 123.6d's
// reading.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "66cc91c0-2122-4a00-a449-ec88f2ddc047",
		Name:         "Leading Performance",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.PickOption{
				Question: "Leading Performance — choose the first letter",
				Options:  effects.LetterOptions(),
				ThenKey:  leadingPerformanceFirst,
			}.Apply(ctx)
		},
	})
}

var leadingPerformanceFirst = effects.OptionPickThen("option-pick/leading-performance-first", func(ctx *effects.Context, r game.OptionPicked) error {
	if r.Option == nil {
		return nil
	}
	return effects.PickOption{
		Question: "Leading Performance — choose the second letter",
		Options:  effects.LetterOptions(r.Option.Label),
		ThenKey:  leadingPerformanceSecond,
		Words:    []string{r.Option.Label},
	}.Apply(ctx)
})

var leadingPerformanceSecond = effects.OptionPickThen("option-pick/leading-performance-second", func(ctx *effects.Context, r game.OptionPicked) error {
	letters := append([]string(nil), r.Words...)
	if r.Option != nil {
		letters = append(letters, r.Option.Label)
	}
	var ids []game.Card
	for _, c := range ctx.Game.Battlefield.Cards {
		if c.Controller != ctx.Controller() || !c.IsCreature() {
			continue
		}
		for _, l := range letters {
			if effects.NameBeginsWithLetter(c.Effective().Name, l) {
				ids = append(ids, c)
				break
			}
		}
	}
	for _, c := range ids {
		if err := (effects.AddCounter{Target: c.InstanceID, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
})
