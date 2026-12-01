package cardssy

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tempest Efreet — {1}{R}{R}{R} Creature — Efreet 3/3 (Legends, #5639):
//
//	"Remove this card from your deck before playing if you're not playing
//	 for ante.
//	 {T}, Sacrifice this creature: Target opponent may pay 10 life. If that
//	 player doesn't, they reveal a card at random from their hand. Exchange
//	 ownership of the revealed card and Tempest Efreet. Put the revealed card
//	 into your hand and Tempest Efreet from anywhere into that player's
//	 graveyard. This change in ownership is permanent."
//
// The first line is deck legality, inert on C2 (#5724, docs/adding-cards.md
// "Ante cards"); the ability is not about the ante. The target opponent is
// asked to pay 10 life (Wand of Ith's life pay-unless; CR 119.4: only a player
// with at least 10 life can pay). Declining, or being unable to pay, reveals a
// card at random from their hand (CR 701.20a, Friendly Fire's keyed random
// pick), and then the two cards exchange owners (CR 407.3, CR 701.12a: only if
// the revealed card is still in that hand and Tempest Efreet is still in the
// game) and each goes to its new owner's zone (CR 400.3): the revealed card
// into your hand, Tempest Efreet from wherever it is into that player's
// graveyard (game.ExchangeOwnershipAndPutForEffect, ADR 0229's 2026-11-30
// amendment). An empty hand reveals nothing and nothing is exchanged.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "272016e1-df1e-4376-9851-af8b1ecba2f4",
		Name:         "Tempest Efreet",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}, Sacrifice this creature: Target opponent may pay 10 life. If that player doesn't, they reveal a card at random from their hand. Exchange ownership of the revealed card and Tempest Efreet. Put the revealed card into your hand and Tempest Efreet from anywhere into that player's graveyard. This change in ownership is permanent.",
			Cost:    effects.Plus(effects.TapCost(), effects.SacrificeThis()),
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect:  tempestEfreetAsk,
		}},
	})
}

// tempestEfreetAsk asks the target opponent to pay 10 life.
func tempestEfreetAsk(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	victim := effects.TargetedPlayer(ctx)
	if victim == uuid.Nil {
		return nil
	}
	pay := effects.LifePayment(10)
	return g.QueuePayUnlessPromptKeyedForEffect(game.PayUnlessKeyedPrompt{
		Chooser:  victim,
		Source:   ctx.Source(),
		Cost:     pay.Words,
		Action:   pay.Action,
		Question: "Tempest Efreet — " + pay.Words + ", or reveal a card at random from your hand and lose it to Tempest Efreet's controller?",
		Then:     tempestEfreetDeclined,
		Carry:    []uuid.UUID{ctx.Controller(), item.SourceCardID},
		Asked:    game.NewAskedItem(item),
	})
}

// tempestEfreetDeclined is the decline: the reveal and the exchange. An on-disk
// key: never renamed, never reused.
var tempestEfreetDeclined = effects.PayUnlessBranches("pay-unless/tempest-efreet-exchange", nil,
	func(ctx *effects.Context, r game.PayUnlessAnswer) error {
		if len(r.Carry) == 0 {
			return nil
		}
		revealed := effects.S82OldB406RevealRandomCardFromHand(ctx, r.Chooser, "Tempest Efreet")
		if revealed == uuid.Nil {
			return nil
		}
		_, err := ctx.Game.ExchangeOwnershipAndPutForEffect(ctx.Controller(),
			game.OwnershipExchangeLeg{Card: revealed, From: game.ZoneHand, To: game.ZoneHand},
			game.OwnershipExchangeLeg{Card: r.Carry[0], To: game.ZoneGraveyard})
		return err
	})
