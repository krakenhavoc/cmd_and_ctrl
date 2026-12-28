package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grizzlegom, Hurloon Hero — {5}{R}{G} Legendary Creature — Minotaur
// Warrior 4/4 (Mystery Booster Commander, S82 GAP batch 3, #5948):
//
//	"Rulebreaker — A deck with this commander can have any land cards.
//	 Whenever Grizzlegom attacks, create a 1/1 white Soldier creature
//	 token for each Plains you control. Draw a card for each Island you
//	 control. Each opponent loses 1 life for each Swamp you control. Put
//	 a +1/+1 counter on Grizzlegom for each Mountain you control. You
//	 gain 1 life for each Forest you control."
//
// One trigger, five instructions in the printed order. Each count is the
// number of lands with that land type its controller controls as the
// instruction is carried out, read as a word of the source's text (CR
// 612.2); a count of zero does nothing. The counters go on only if
// Grizzlegom is still the same permanent (CR 400.7). The Rulebreaker
// paragraph is a deckbuilding exception, read by deck validation off the
// oracle text (internal/deck, rulebreaker.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3f5db55a-8bae-4e97-86bd-f2a2dacf07a4",
		Name:         "Grizzlegom, Hurloon Hero",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisAttacks("Grizzlegom, Hurloon Hero — Soldiers for each Plains, cards for each Island, drain for each Swamp, counters for each Mountain, life for each Forest",
				grizzlegomAttack()),
		},
	})
}

// landsOfTypeYouControl counts the lands with the land type `word` that
// `player` controls, reading the word through the reader's text.
func landsOfTypeYouControl(g *game.Game, reader *game.Card, item *game.StackItem, word string) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsLand() && game.ThroughTextOf(reader, c).HasSubtypeWord(word) {
			n++
		}
	}
	return n
}

// grizzlegomForEach is one sentence of the attack trigger: `then` with the
// number of lands of the type `word` you control, when there are any. Each is a
// step, so a sentence counts what the ones before it did (CR 608.2c).
func grizzlegomForEach(word string, then func(ctx *effects.Context, n int) error) effects.Applier {
	return effects.Instruction(func(ctx *effects.Context) error {
		card, ok := ctx.Game.LookupCardForEffect(ctx.Source())
		if !ok {
			return nil
		}
		n := landsOfTypeYouControl(ctx.Game, &card, ctx.Item, word)
		if n == 0 {
			return nil
		}
		return then(ctx, n)
	})
}

func grizzlegomAttack() effects.Effect {
	return effects.Do(
		grizzlegomForEach("Plains", func(ctx *effects.Context, n int) error {
			return effects.CreateToken{Template: effects.TokenCard("1/1 white Soldier"), N: n}.Apply(ctx)
		}),
		grizzlegomForEach("Island", func(ctx *effects.Context, n int) error {
			return effects.DrawCards{N: n}.Apply(ctx)
		}),
		grizzlegomForEach("Swamp", func(ctx *effects.Context, n int) error {
			return effects.EachOpponentLosesLife{N: n}.Apply(ctx)
		}),
		grizzlegomForEach("Mountain", func(ctx *effects.Context, n int) error {
			if !effects.OnBattlefield(ctx.Game, ctx.Source()) || effects.SourceIsNewObject(ctx.Game, ctx.Item) {
				return nil
			}
			return effects.AddCounter{Target: ctx.Source(), Kind: game.CounterPlusOne, N: n}.Apply(ctx)
		}),
		grizzlegomForEach("Forest", func(ctx *effects.Context, n int) error {
			return effects.GainLife{Amount: n}.Apply(ctx)
		}),
	)
}
