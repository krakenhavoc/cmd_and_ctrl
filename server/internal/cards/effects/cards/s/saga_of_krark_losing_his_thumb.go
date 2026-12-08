package cardss

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Saga of Krark Losing His Thumb — {3}{U}{R} Enchantment — Saga (Unknown
// Event playtest, S82 seam S10-07, #6479, Q27 (a)):
//
//	"Flip Ahead (If you would put a lore counter on this saga, instead flip
//	 a coin. If you lose the flip, don't put a counter on and repeat the
//	 current chapter.)
//	 I — Add {U}{R}.
//	 II — Create a token that's a copy of Krark, the Thumbless and a token
//	 that's a copy of Krark's Thumb. (Keep in mind they're both legendary!)
//	 III — Choose target opponent. Flip a coin with them. The loser of the
//	 flip loses a quarter of their life, rounded up."
//
// Flip Ahead is a replacement of each lore counter its controller would put
// on it: the counter is not placed, and the controller calls a coin (the
// engine's keyed coin call, so the placement never waits: the turn-based
// action's window settles at once, CR 714.3c). Won, the counter goes on,
// marked so Flip Ahead does not apply to it again (CR 614.5) while every
// other lore-counter replacement does; lost, the current chapter triggers
// again (game.RepeatSagaChapterForEffect). Two counters at once are two
// flips, one after the other. A lore counter another player puts on it is
// not one "you" would put, and goes on as usual.
//
// Chapter II copies the catalog's Krark, the Thumbless and Krark's Thumb
// (the legend rule then applies as usual). Chapter III is the owner's Q27
// reading (docs/rulings/un-readings.md): you flip; if you lose, you are the
// loser, and if you win, the target opponent is. A quarter of a life total
// of 0 or less is nothing.
func init() {
	krarkSagaFlipped = effects.CoinFlipThen("coin-flip/saga-of-krark-flip-ahead", krarkSagaFlippedBody)
	const name = "Saga of Krark Losing His Thumb"
	three := effects.ChapterTrigger(3, effects.SagaChapterLabel(name, 3, "flip a coin with target opponent; the loser loses a quarter of their life, rounded up"), krarkSagaThree)
	three.Targets = effects.TargetPlayer("target opponent", effects.Opponent())
	effects.Register(effects.Spec{
		OracleID:        "f4226b45-88c5-429f-bec1-6fbee6ef7c55",
		Name:            name,
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"In chapter III you flip the coin: if you lose the flip you are the loser, and if you win it the target opponent is."},
		Replacements:    []game.ReplacementEffect{krarkSagaFlipAhead()},
		Triggered: []game.TriggeredAbility{
			effects.ChapterTrigger(1, effects.SagaChapterLabel(name, 1, "add {U}{R}"), effects.Do(effects.AddMana{Produced: "{U}{R}"})),
			effects.ChapterTrigger(2, effects.SagaChapterLabel(name, 2, "create a token copy of Krark, the Thumbless and of Krark's Thumb"), krarkSagaTwo),
			three,
		},
	})
}

const (
	krarkTheThumblessOracle = "18e421c0-2879-4ad8-b027-397f168dfbc2"
	krarksThumbOracle       = "a97c8482-775c-4f11-9872-25b4f9bfcb1a"
)

// krarkSagaFlipAhead is Flip Ahead: each lore counter its controller would
// put on it becomes a coin call.
func krarkSagaFlipAhead() game.ReplacementEffect {
	return game.ReplacementEffect{
		Watches: []game.EventKind{game.EventCounterPlaced},
		AppliesTo: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) bool {
			return src != nil && ev.Kind == game.RepEventCounter && ev.CounterTarget == src.InstanceID &&
				ev.CounterName == game.CounterLore && ev.CounterDelta > 0 && !ev.CounterAfterFlip &&
				ev.CounterPlacer == src.Controller
		},
		Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
			n := ev.CounterDelta
			ev.Cancel()
			krarkSagaAskFlip(g, src.Controller, src.InstanceID, n)
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		SelfReplacement: true,
		Label:           "Saga of Krark Losing His Thumb — Flip Ahead",
	}
}

// krarkSagaAskFlip asks the controller to call the coin for one of `n` lore
// counters.
func krarkSagaAskFlip(g *game.Game, controller, saga uuid.UUID, n int) {
	g.FlipCoinForEffect(game.CoinFlipSpec{
		Flipper:  controller,
		Source:   saga,
		Question: "Saga of Krark Losing His Thumb — Flip Ahead: call the coin flip (win: put the lore counter on; lose: repeat the current chapter)",
		ThenKey:  krarkSagaFlipped,
		Carry:    []uuid.UUID{saga},
		Nums:     []int{n},
	})
}

// krarkSagaFlipped settles one Flip Ahead flip and asks the next
// (krarkSagaFlippedBody). An on-disk key: never renamed, never reused.
// Registered at the top of the card's init, since its body asks the next
// flip with it.
var krarkSagaFlipped game.CoinFlipThen

func krarkSagaFlippedBody(ctx *effects.Context, r game.CoinFlipped) error {
	saga := effects.CarriedID(r.Carry, 0)
	g := ctx.Game
	if effects.WonFirstFlip(r) {
		if err := g.PutCounterAfterFlipForEffect(r.Flipper, saga, game.CounterLore, 1); err != nil {
			return err
		}
	} else {
		g.RepeatSagaChapterForEffect(saga)
	}
	if left := effects.CarriedNum(r.Nums, 0) - 1; left > 0 {
		if c, ok := effects.BattlefieldCardForEffect(g, saga); ok && c.Controller == r.Flipper {
			krarkSagaAskFlip(g, r.Flipper, saga, left)
		}
	}
	return nil
}

// krarkSagaTwo creates a token copy of each of the two catalog cards.
func krarkSagaTwo(g *game.Game, item *game.StackItem) error {
	if game.CatalogCardPool == nil {
		return nil
	}
	var groups []game.TokenGroup
	for _, oracle := range []string{krarkTheThumblessOracle, krarksThumbOracle} {
		tmpl, ok := game.CatalogCardPool.CatalogCardTemplate(oracle)
		if !ok {
			continue
		}
		groups = append(groups, game.TokenGroup{Template: effects.CopiedToken(effects.TokenCopyTemplateFromCard(tmpl)), Count: 1})
	}
	if len(groups) == 0 {
		return nil
	}
	return g.CreateTokensKeyedForEffect(game.TokenCreation{
		Controller: item.Controller,
		Source:     item.SourceCardID,
		Groups:     groups,
	}, game.KeyedTail{})
}

// krarkSagaThree has the controller call the coin against the target
// opponent.
func krarkSagaThree(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	opp, ok := effects.FirstLegalPlayerTarget(ctx)
	if !ok {
		return nil
	}
	g.FlipCoinForEffect(game.CoinFlipSpec{
		Flipper:  item.Controller,
		Source:   item.SourceCardID,
		Question: "Saga of Krark Losing His Thumb — call the coin flip (the loser loses a quarter of their life, rounded up)",
		ThenKey:  krarkSagaLoser,
		Carry:    []uuid.UUID{opp},
	})
	return nil
}

// krarkSagaLoser: lost, you lose a quarter of your life; won, the opponent
// does. An on-disk key: never renamed, never reused.
var krarkSagaLoser = effects.CoinFlipThen("coin-flip/saga-of-krark-loser", func(ctx *effects.Context, r game.CoinFlipped) error {
	if r.Result.Stopped || len(r.Result.Won) == 0 {
		return nil
	}
	loser := r.Flipper
	if effects.WonFirstFlip(r) {
		loser = effects.CarriedID(r.Carry, 0)
	}
	p := ctx.Game.PlayerByIDForEffect(loser)
	if p == nil || p.Eliminated || p.Life <= 0 {
		return nil
	}
	return ctx.Game.ChangePlayerLifeForEffect(r.Source, loser, -((p.Life + 3) / 4))
})
