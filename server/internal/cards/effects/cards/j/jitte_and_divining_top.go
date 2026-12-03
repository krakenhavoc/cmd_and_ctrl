package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jitte and Divining Top — Legendary Artifact — Equipment {2} (Unknown Event, S82
// gap7 batch f059, #6479):
//
//	"Whenever equipped creature deals combat damage, put 2 charge counters on
//	 Jitte and Divining Top.
//	 Remove a charge counter from Jitte and Divining Top: Choose one —
//	 • You gain 2 life.
//	 • Look at the top 3 cards of your library, then put them back in any order.
//	 • Tap Jitte and Divining Top. If you do, draw a card, then put Jitte and
//	   Divining Top on top of its owner's library.
//	 Equip {1}"
//
// Lost Jitte's shape (one trigger per combat damage step, a counter removed as a
// cost, a modal ability, Equip) with Umezawa's two counters. The third bullet taps
// the artifact as it resolves and only an artifact that really became tapped draws
// and tucks, in Sensei's Divining Top's order: the draw comes off the library as
// the player left it, then the artifact goes on top of its owner's library; a
// Jitte that has left and come back is a new object and is not tucked (CR 400.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6ca93de3-b2b0-435c-8a35-fb5518a12c25",
		Name:         "Jitte and Divining Top",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverEquippedCreatureDealsCombatDamage("Jitte and Divining Top — put 2 charge counters on it",
				effects.Do(effects.CounterOnThis{Kind: game.CounterCharge, N: 2})),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "Remove a charge counter from Jitte and Divining Top: Choose one — you gain 2 life; or look at the top 3 cards of your library, then put them back in any order; or tap it, then draw a card and put it on top of its owner's library.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.RemoveCountersFromThis("charge", 1),
				Modes: effects.ChooseOne(
					effects.ModeDoing("You gain 2 life.", nil,
						func(item *game.StackItem, ctx *effects.Context, _ int) error {
							return effects.GainLife{Player: item.Controller, Amount: 2}.Apply(ctx)
						}),
					effects.ModeDoing("Look at the top 3 cards of your library, then put them back in any order.", nil,
						func(item *game.StackItem, ctx *effects.Context, _ int) error {
							return effects.LookAtTop{Player: item.Controller, N: 3}.Apply(ctx)
						}),
					effects.ModeDoing("Tap Jitte and Divining Top. If you do, draw a card, then put Jitte and Divining Top on top of its owner's library.", nil,
						jitteAndTopTapDrawTuck),
				),
			},
			effects.EquipAbility("{1}"),
		},
	})
}

// jitteAndTopTapDrawTuck is the third bullet: tap the artifact; if it was
// untapped and is now tapped, draw a card, then tuck it. The draw is a step of its
// own so the tuck waits for any prompt the draw asks (CR 608.2c).
func jitteAndTopTapDrawTuck(item *game.StackItem, ctx *effects.Context, _ int) error {
	if effects.SourceIsNewObject(ctx.Game, item) || !effects.OnBattlefield(ctx.Game, item.SourceCardID) {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(item.SourceCardID)
	if !ok || c.Tapped {
		return nil
	}
	if err := (effects.TapTarget{Target: item.SourceCardID}).Apply(ctx); err != nil {
		return err
	}
	if c, ok = ctx.Game.LookupCardForEffect(item.SourceCardID); !ok || !c.Tapped {
		return nil
	}
	return effects.DrawThenTuckThis()(ctx.Game, item)
}
