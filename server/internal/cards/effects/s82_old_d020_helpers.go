package effects

import (
	"fmt"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d020_helpers.go — shapes Odyssey gap batch d020 (#5613): the "Rites"
// cycle's "Discard any number of cards" and Rotting Giant's sacrifice-unless.

// OldD020DiscardAnyNumber is "Discard any number of cards" as an instant or
// sorcery resolves: the controller picks any number of cards from their hand
// (zero too, CR 701.9a), and `then` runs with what really left it
// (game.DiscardsDone.Discarded, and .Item the spell that asked). An empty hand
// has nothing to discard and nothing hanging off it, so nothing is asked.
func OldD020DiscardAnyNumber(ctx *Context, question string, then game.DiscardThen) error {
	hand := len(AllHandCardIDs(ctx.Game, ctx.Controller()))
	if hand == 0 {
		return nil
	}
	return ctx.Game.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
		Player:   ctx.Controller(),
		Source:   ctx.Source(),
		N:        hand,
		UpTo:     true,
		Question: question,
		Asked:    game.NewAskedItem(ctx.Item),
	}, then, nil)
}

// OldD020DiscardedContext is the Context a discard-any-number tail runs
// against: the asking spell as it was cast, or a stand-in for its controller.
func OldD020DiscardedContext(g *game.Game, r game.DiscardsDone) *Context {
	if r.Item != nil {
		return NewContext(g, r.Item)
	}
	return KeyedContext(g, r.Player, r.Source)
}

// OldD020CounterUnlessThreePerCard is Rites of Refusal's counter: "counter
// target spell unless its controller pays {3} for each card discarded this
// way". The target is read as the spell asked (still on the stack, CR 608.2b);
// no card discarded means {0}, which is always paid, so nothing is countered.
func OldD020CounterUnlessThreePerCard(ctx *Context, discarded int) error {
	if discarded <= 0 {
		return nil
	}
	t, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	return ctx.Game.QueueCounterUnlessPaidForEffect(game.CounterUnlessPaidPrompt{
		StackItem: t.ID,
		Source:    ctx.Source(),
		Cost:      fmt.Sprintf("{%d}", 3*discarded),
		Question:  fmt.Sprintf("Rites of Refusal — pay {%d} or your spell is countered", 3*discarded),
	})
}

// oldD020SacrificeIt is the declined branch of a sacrifice-unless: the
// permanent that asked is sacrificed. An on-disk key: never renamed, never
// reused.
var oldD020SacrificeIt = PayUnlessBranches("pay-unless/old-d020-sacrifice-it", nil,
	func(ctx *Context, r game.PayUnlessAnswer) error {
		return SacrificePermanent{Target: r.Source}.Apply(ctx)
	})

// OldD020SacrificeUnlessExileFromGraveyard is "sacrifice it unless you exile a
// card from your graveyard" as a trigger body (Rotting Giant): "unless you
// exile" is a payment you may make as this resolves (CR 118.12a), and an empty
// graveyard cannot make it.
func OldD020SacrificeUnlessExileFromGraveyard(label string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		cost, action := ExileFromGraveyardPayment(1).Prompt()
		return UpkeepPayUnless{
			Chooser:  item.Controller,
			Cost:     cost,
			Action:   action,
			Question: label,
			Else:     oldD020SacrificeIt,
		}.Apply(NewContext(g, item))
	}
}
