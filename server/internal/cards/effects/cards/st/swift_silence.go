package cardsst

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Swift Silence — Instant {2}{W}{U}{U} (Dissension, S82 gap batch d076, #5598):
//
//	"Counter all other spells. Draw a card for each spell countered this way."
//
// Glen Elendra's Answer's counted sweep: every other spell on the stack, the
// set read once as it resolves (CR 608.2h), each countered in turn through
// Game.CounterKeyedForEffect, whose continuation is told whether it really was.
// A spell that can't be countered stays and draws nothing; one a replacement
// turned into an exile counters nothing. The cards are drawn once the last
// counter has settled, as many as were countered, so the sweep is data (a keyed
// chain carrying the spells and the count) and a counter paused on a CR 616.1
// ordering prompt is a restore point. Abilities are not spells and stay.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ec45caf7-2051-463d-bf70-3dda671d6ce2",
		Name:         "Swift Silence",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			var spells []*game.StackItem
			for id, it := range ctx.Game.StackMeta {
				if it != nil && id != item.ID && it.Kind == game.StackItemSpell {
					spells = append(spells, it)
				}
			}
			// Top of the stack first, for a deterministic order.
			sort.Slice(spells, func(i, j int) bool { return spells[i].Seq > spells[j].Seq })
			chain := ctx.ItemTail(swiftSilenceNext)
			for _, it := range spells {
				chain.Carry = append(chain.Carry, it.ID)
			}
			chain.Nums = []int{0, 0}
			return chain.Run(ctx.Game, nil)
		},
	})
}

// swiftSilenceNext counters the next spell of the sweep and adds up what was
// countered. Carry is the swept spells in order; Nums are the next one's index
// and the count so far. The previous counter's outcome is IDs (the spell when
// it was countered). When the sweep is done it draws a card for each spell
// countered. An on-disk key: never renamed, never reused.
var swiftSilenceNext = effects.CardTail("then/gap5-d076-swift-silence-counter-next", func(ctx *effects.Context, o game.TailOutcome) error {
	t := o.Tail
	if len(t.Nums) < 2 {
		return nil
	}
	next, countered := t.Nums[0], t.Nums[1]+len(o.IDs)
	if next < len(t.Carry) {
		step := t
		step.Nums = []int{next + 1, countered}
		return ctx.Game.CounterKeyedForEffect(t.Carry[next], step)
	}
	if countered == 0 {
		return nil
	}
	return effects.DrawCards{N: countered}.Apply(ctx)
})
