package cardsx

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Zyym, Mesmeric Lord — Legendary Creature — Vampire Wizard {1}{U}{B}{B},
// 3/4 (Mystery Booster Commander playtest card; S82 GAP9 S9-13, batch
// h023, #6479):
//
//	"Flying, deathtouch
//	 When Zyym, Mesmeric Lord enters the battlefield, target opponent
//	 chooses an order for the cards in their hand, then reveals them one by
//	 one until you say stop. That player then discards the most recently
//	 revealed card."
//
// The order and the reveals are one hidden pick per card, in sequence:
// the opponent picks the next card of their order from the cards in their
// hand not yet revealed (a choose_cards prompt over their own hand, which
// only they see), it is revealed to the table, and Zyym's controller is
// asked whether to stop (a keyed confirm). The opponent fixing the whole
// order first and fixing it one card at a time are the same choice: the
// only thing they learn between two picks is that the controller did not
// stop, which an order chosen up front already assumes, and nobody else
// sees an unrevealed card either way. So no hand-ordering prompt is
// needed and the wire does not change.
//
// When the controller stops, or the last card of the hand is revealed (no
// stop to ask then), the opponent discards the most recently revealed
// card (DiscardCardsKeyedForEffect: madness and discard triggers see it).
// A one-card remainder is picked for the opponent, since they have no
// choice to make. An empty hand reveals and discards nothing.
//
// No simplification.
func init() {
	// Registered here, not in their var declarations: the reveal loop
	// refers to itself through both keys.
	zyymPicked = effects.AskedPick("choose-cards/zyym-mesmeric-lord-next", zyymPickedBody)
	zyymStop = game.RegisterConfirmThen("confirm/zyym-mesmeric-lord-stop", zyymStopBody)
	effects.Register(effects.Spec{
		OracleID:        "fbd4ffd6-1ffb-4822-9ee8-ee2133e03b4b",
		Name:            "Zyym, Mesmeric Lord",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "deathtouch"},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Zyym, Mesmeric Lord — target opponent orders their hand and reveals it one card at a time until you say stop, then discards the most recently revealed card",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					opp := effects.OpponentTarget(ctx)
					if opp == uuid.Nil {
						return nil
					}
					return zyymNext(ctx, opp, nil)
				}), effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}

// zyymNext asks the opponent for the next card of their order, or, with
// nothing left to reveal, has them discard the last one revealed.
func zyymNext(ctx *effects.Context, opp uuid.UUID, revealed []uuid.UUID) error {
	p := ctx.Game.PlayerByIDForEffect(opp)
	if p == nil {
		return nil
	}
	var left []uuid.UUID
	for _, c := range p.Hand.Cards {
		if !slices.Contains(revealed, c.InstanceID) {
			left = append(left, c.InstanceID)
		}
	}
	switch len(left) {
	case 0:
		return zyymDiscardLast(ctx, opp, revealed)
	case 1:
		return zyymReveal(ctx, opp, revealed, left[0])
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    opp,
		FromPlayer: opp,
		Source:     ctx.Source(),
		Question:   "Zyym, Mesmeric Lord — reveal the next card of your hand's order",
		Cards:      left,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneHand,
		ThenKey:    zyymPicked,
		Carry:      slices.Clone(revealed),
		Asked:      game.NewAskedItem(ctx.Item),
	})
	return nil
}

// zyymPicked reveals the card the opponent picked. An on-disk key.
var zyymPicked game.ChooseCardsThen

func zyymPickedBody(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		// The hand changed under the prompt: the most recent reveal stands.
		return zyymDiscardLast(ctx, r.Chooser, r.Carry)
	}
	return zyymReveal(ctx, r.Chooser, r.Carry, r.Picked[0])
}

// zyymReveal reveals `next`, then asks the controller whether to stop,
// unless it was the last card in the hand.
func zyymReveal(ctx *effects.Context, opp uuid.UUID, revealed []uuid.UUID, next uuid.UUID) error {
	revealed = append(slices.Clone(revealed), next)
	ctx.Game.RevealForEffect(game.RevealSpec{
		Player: opp,
		Source: ctx.Source(),
		Cards:  []uuid.UUID{next},
		Reason: "Zyym, Mesmeric Lord — reveal the next card",
	})
	p := ctx.Game.PlayerByIDForEffect(opp)
	more := false
	if p != nil {
		for _, c := range p.Hand.Cards {
			if !slices.Contains(revealed, c.InstanceID) {
				more = true
				break
			}
		}
	}
	if !more {
		return zyymDiscardLast(ctx, opp, revealed)
	}
	name := "that card"
	if c, ok := ctx.Game.LookupCardForEffect(next); ok {
		name = c.Name
	}
	_, err := ctx.Game.QueueConfirmKeyedForEffect(game.ConfirmPrompt{
		Chooser:      ctx.Controller(),
		Source:       ctx.Source(),
		Question:     "Zyym, Mesmeric Lord — stop here? They discard " + name + ".",
		AcceptLabel:  "Stop",
		DeclineLabel: "Reveal the next card",
		Asked:        game.NewAskedItem(ctx.Item),
	}, zyymStop, append([]uuid.UUID{opp}, revealed...))
	return err
}

// zyymStop is the controller's answer. Carry is the opponent, then the
// cards revealed in order. An on-disk key.
var zyymStop game.ConfirmThen

func zyymStopBody(g *game.Game, r game.ConfirmAnswer) error {
	if len(r.Carry) == 0 {
		return nil
	}
	ctx := effects.NewContext(g, r.Item)
	opp, revealed := r.Carry[0], r.Carry[1:]
	if r.Accepted {
		return zyymDiscardLast(ctx, opp, revealed)
	}
	return zyymNext(ctx, opp, revealed)
}

// zyymDiscardLast has the opponent discard the most recently revealed card.
func zyymDiscardLast(ctx *effects.Context, opp uuid.UUID, revealed []uuid.UUID) error {
	if len(revealed) == 0 {
		return nil
	}
	return ctx.Game.DiscardCardsKeyedForEffect(opp, revealed[len(revealed)-1:], ctx.Source(), game.KeyedTail{})
}
