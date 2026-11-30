package cardsw

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Wand of Ith — Artifact {4} (The Dark, S82 OLD b862, #5638):
//
//	"{3}, {T}: Target player reveals a card at random from their hand. If it's a
//	 land card, that player discards it unless they pay 1 life. If it isn't a land
//	 card, the player discards it unless they pay life equal to its mana value.
//	 Activate only during your turn."
//
// Friendly Fire's keyed random reveal from the target's hand, then a pay-unless
// whose payment is life, asked of the TARGET player (not the Wand's controller):
// 1 for a land card, the card's mana value otherwise (a nonland card of mana
// value 0 costs nothing to keep). Declining, or a life total that can't pay
// (CR 119.4, 119.8), discards the revealed card, if it is still in that hand,
// as an effect. An empty hand reveals nothing; a target that is no longer legal
// does nothing (CR 608.2b). Only during its controller's turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3ec1ccd7-4970-4032-be7a-9e76ca6a139e",
		Name:         "Wand of Ith",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "{3}, {T}: Target player reveals a card at random from their hand. If it's a land card, that player discards it unless they pay 1 life. If it isn't a land card, the player discards it unless they pay life equal to its mana value. Activate only during your turn.",
			Cost:      effects.Plus(effects.ManaCost("{3}"), effects.TapCost()),
			Targets:   effects.TargetPlayer("target player"),
			Condition: effects.DuringYourTurn(),
			Effect:    wandOfIthReveal,
		}},
	})
}

// wandOfIthReveal reveals the card and asks its owner to pay life or discard it.
func wandOfIthReveal(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	victim := effects.TargetedPlayer(ctx)
	if victim == uuid.Nil {
		return nil
	}
	id := effects.S82OldB406RevealRandomCardFromHand(ctx, victim, "Wand of Ith")
	if id == uuid.Nil {
		return nil
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	life := 1
	if !c.IsLand() {
		life, _ = g.ManaValueForEffect(c)
	}
	if life <= 0 {
		return nil
	}
	pay := effects.LifePayment(life)
	return g.QueuePayUnlessPromptKeyedForEffect(game.PayUnlessKeyedPrompt{
		Chooser:  victim,
		Source:   ctx.Source(),
		Cost:     pay.Words,
		Action:   pay.Action,
		Question: "Wand of Ith — " + pay.Words + ", or discard " + c.Name + "?",
		Then:     wandOfIthDeclined,
		Carry:    []uuid.UUID{ctx.Controller(), id},
		Asked:    game.NewAskedItem(item),
	})
}

// wandOfIthDeclined discards the revealed card: the payment was declined or
// could not be made. An on-disk key: never renamed, never reused.
var wandOfIthDeclined = effects.PayUnlessBranches("pay-unless/wand-of-ith-discard", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 {
			return nil
		}
		return ctx.Game.DiscardCardsKeyedForEffect(r.Chooser, []uuid.UUID{r.Carry[0]}, ctx.Source(), game.KeyedTail{})
	})
