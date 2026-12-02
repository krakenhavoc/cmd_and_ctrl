package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d033_helpers.go — shared shapes of gap batch d033 (S82 OLD, #5609).
// A file of its own, so concurrent batches never collide.

// SacrificeAForestForThreeRG is "{T}, Sacrifice a Forest: Add three mana in any
// combination of {R} and/or {G}." (Goblin Clearcutter): a mana ability whose
// cost taps its source and sacrifices a Forest, producing three independent
// {R|G} slots, one colour pick each.
func SacrificeAForestForThreeRG() ManaAbility {
	return ManaAbility{
		Cost: ManaAbilityCost{
			Tap:            true,
			SacrificeOther: B27SacrificeAForest(),
		},
		Produced: "{R|G}{R|G}{R|G}",
		Label:    "{T}, Sacrifice a Forest: Add three mana in any combination of {R} and/or {G}",
		Answers:  game.AnswerValue,
	}
}

// OldD033EachPlayerFlips is "each player flips a coin. Each player whose coin
// comes up tails sacrifices a creature of their choice." (Goblin Assassin).
// Every player flips in APNAP order (CR 101.4), one call prompt at a time; the
// players who lose are carried forward by value, and once the last has flipped
// they all sacrifice together, each choosing their own creature (CR 701.21a).
func OldD033EachPlayerFlips(g *game.Game, item *game.StackItem) error {
	order := ApnapPlayers(g)
	if len(order) == 0 {
		return nil
	}
	oldD033Flip(g, item.SourceCardID, order[0], order[1:], nil, item)
	return nil
}

// oldD033Flip queues `flipper`'s coin. `rest` are the players still to flip and
// `losers` (player ids as strings) those whose coin has come up tails so far.
func oldD033Flip(g *game.Game, source, flipper uuid.UUID, rest []uuid.UUID, losers []string, asked *game.StackItem) {
	g.FlipCoinForEffect(game.CoinFlipSpec{
		Flipper:  flipper,
		Source:   source,
		Question: "Goblin Assassin — call the coin flip (lose it and you sacrifice a creature)",
		ThenKey:  oldD033Flipped,
		Carry:    rest,
		Words:    losers,
		Asked:    game.NewAskedItem(asked),
	})
}

// oldD033Flipped settles one player's call and goes on to the next, or, after
// the last, makes the losers sacrifice. An on-disk key: never renamed, never
// reused.
// oldD033Flipped is set by its own registration below: the continuation asks
// the next player's flip with this same key, which a one-step initializer would
// make an initialization cycle.
var oldD033Flipped game.CoinFlipThen

var _ = func() bool {
	oldD033Flipped = CoinFlipThen("coin-flip/goblin-assassin", oldD033Settle)
	return true
}()

func oldD033Settle(ctx *Context, r game.CoinFlipped) error {
	losers := append([]string(nil), r.Words...)
	if len(r.Result.Won) == 0 || !r.Result.Won[0] {
		losers = append(losers, r.Flipper.String())
	}
	if len(r.Carry) > 0 {
		oldD033Flip(ctx.Game, r.Source, r.Carry[0], r.Carry[1:], losers, r.Asked)
		return nil
	}
	var players []uuid.UUID
	for _, s := range losers {
		if id, err := uuid.Parse(s); err == nil {
			players = append(players, id)
		}
	}
	if len(players) == 0 {
		return nil
	}
	ctx.Game.PlayersSacrificeForEffect(r.Source, players, SacrificeSpec("a creature", Creature()), "Sacrifice a creature")
	return nil
}
