package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// memory_jar_hands.go — the hand swap Memory Jar and Magus of the Jar share
// ("Each player exiles all cards from their hand face down and draws seven
// cards. At the beginning of the next end step, each player discards their
// hand and returns to their hand each card they exiled this way."). The
// activation cost is the card's own; this is the effect (S82 #5458).

// MemoryJarHandSwap is the effect of Memory Jar's and Magus of the Jar's
// ability, as written on each of them.
func MemoryJarHandSwap() Effect {
	return Do(
		Instruction(func(ctx *Context) error {
			return EachPlayerInTurn(ctx.Game, ctx.ItemTail(memoryJarExileStep), ApnapPlayers(ctx.Game), nil,
				ctx.ItemTail(memoryJarScheduleReturn), memoryJarExileAct)
		}),
		Instruction(func(ctx *Context) error {
			for _, id := range ApnapPlayers(ctx.Game) {
				if err := (DrawCards{Player: id, N: 7}).Apply(ctx); err != nil {
					return err
				}
			}
			return nil
		}),
	)
}

// memoryJarExileStep is one step of the each-player exile chain. An on-disk
// key: never renamed, never reused.
var memoryJarExileStep = RegisterEachPlayerStep("memory-jar/exile-hand-step", memoryJarExileAct)

// memoryJarExileAct exiles one player's whole hand face down.
func memoryJarExileAct(ctx *Context, player uuid.UUID, _ int, step game.KeyedTail) error {
	return ctx.Game.ExileHandFaceDownKeyedForEffect(player, step)
}

// memoryJarScheduleReturn runs once every hand is exiled, told every card
// exiled this way: it schedules the end-step discard and return over
// exactly those objects. An on-disk key: never renamed, never reused.
var memoryJarScheduleReturn = CardTail("memory-jar/schedule-return", func(ctx *Context, o game.TailOutcome) error {
	var objs []game.ObjectRef
	for _, id := range o.IDs {
		if z := ctx.Game.FindCardZoneForEffect(id); z != nil && z.Kind == game.ZoneExile {
			objs = append(objs, game.ObjectRef{ID: id, Epoch: ctx.Game.ObjectEpochForEffect(id)})
		}
	}
	return ScheduleDelayedTrigger{
		At:     game.StepEnd,
		Label:  "Each player discards their hand and returns to their hand each card they exiled this way",
		Body:   memoryJarReturnBody,
		Params: game.EffectParams{Objects: objs},
	}.Apply(ctx)
})

// memoryJarReturnBody is the delayed trigger: discard every hand, then
// return the cards still exiled. An on-disk key: never renamed, never
// reused.
var memoryJarReturnBody = game.DelayedBody("memory-jar/discard-and-return", func(g *game.Game, item *game.StackItem, _ game.EffectParams) error {
	return memoryJarDiscardThenReturn.Run(NewContext(g, item))
})

// memoryJarDiscardThenReturn is the delayed trigger's two instructions in
// the order written (CR 608.2c): the return waits for a prompt a discard
// asked (madness, a CR 616 order). Each step reads the trigger's own item,
// so a table restored between them still returns the cards. An on-disk key.
var memoryJarDiscardThenReturn = RegisterThenSteps("then-steps/memory-jar-discard-and-return",
	Instruction(func(ctx *Context) error {
		for _, id := range ApnapPlayers(ctx.Game) {
			p := ctx.Game.PlayerByIDForEffect(id)
			if p == nil || p.Hand.Size() == 0 {
				continue
			}
			hand := make([]uuid.UUID, len(p.Hand.Cards))
			for i, c := range p.Hand.Cards {
				hand[i] = c.InstanceID
			}
			if err := ctx.Game.DiscardCardsKeyedForEffect(id, hand, ctx.Source(), game.KeyedTail{}); err != nil {
				return err
			}
		}
		return nil
	}),
	Instruction(func(ctx *Context) error {
		var back []uuid.UUID
		for _, ref := range ctx.Item.Params.Objects {
			z := ctx.Game.FindCardZoneForEffect(ref.ID)
			if z != nil && z.Kind == game.ZoneExile && ctx.Game.ObjectEpochForEffect(ref.ID) == ref.Epoch {
				back = append(back, ref.ID)
			}
		}
		if len(back) > 0 {
			ctx.Game.BounceCardsToHandForEffect(back)
		}
		return nil
	}),
)
