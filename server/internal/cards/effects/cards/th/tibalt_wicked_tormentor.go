package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Tibalt, Wicked Tormentor — Legendary Planeswalker — Tibalt {3}{R}{R},
// loyalty 3 (Alchemy: Innistrad, Arena; S82 gap7 batch f210, #6479):
//
//	"+1: Add {R}{R}. Draft a card from Tibalt, Wicked Tormentor's
//	 spellbook, then exile it. Until end of turn, you may cast that card.
//	 +1: Tibalt, Wicked Tormentor deals 4 damage to target creature or
//	 planeswalker unless its controller has Tibalt deal 4 damage to them.
//	 If they do, you may discard a card. If you do, draw a card.
//	 −X: Create X 1/1 red Devil creature tokens with "When this creature
//	 dies, it deals 1 damage to any target.""
//
// The first ability adds its mana as it resolves (a loyalty ability is not
// a mana ability, CR 605.1a), drafts through the S7-18 seam
// (spellbooks.go) into the hand, exiles the drafted card, and grants a
// cast-only permission on that exiled object until end of turn (the
// normal cost is paid, at the card's normal timing).
//
// The second asks the target's controller (a keyed pay-unless whose
// payment is the damage, CR 118.12): declining deals 4 to the target;
// taking it lets Tibalt's controller rummage one card.
//
// The third is LoyaltyMinusX (CR 606.6) over the catalog's Devil token.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "91fbc00a-0a2b-4351-8717-5228c72fd825",
		Name:            "Tibalt, Wicked Tormentor",
		Completeness:    effects.CompletenessFull,
		StartingLoyalty: 3,
		XMatters:        true,
		Activated: []effects.ActivatedAbility{
			{
				Label: "+1: Add {R}{R}. Draft a card from Tibalt, Wicked Tormentor's spellbook, then exile it. Until end of turn, you may cast that card.",
				Cost:  effects.LoyaltyCost(1),
				Effect: effects.Do(
					effects.AddMana{Produced: "{R}{R}"},
					effects.DraftFromSpellbook{Book: effects.CheckSpellbook("Tibalt, Wicked Tormentor"), ThenTail: tibaltWickedTormentorExile},
				),
			},
			{
				Label:   "+1: Tibalt, Wicked Tormentor deals 4 damage to target creature or planeswalker unless its controller has Tibalt deal 4 damage to them. If they do, you may discard a card. If you do, draw a card.",
				Cost:    effects.LoyaltyCost(1),
				Targets: effects.TargetPermanent("target creature or planeswalker", effects.Or(effects.Creature(), effects.Planeswalker())),
				Purpose: effects.DamagingUntargetedPlayer(effects.ForTargets(effects.DamageToTarget(0, 4))),
				Effect:  tibaltWickedTormentorAsk,
			},
			{
				Label: "−X: Create X 1/1 red Devil creature tokens with \"When this creature dies, it deals 1 damage to any target.\"",
				Cost:  effects.LoyaltyMinusX(),
				Effect: effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					return effects.CreateToken{Template: effects.DevilToken(), N: ctx.X()}.Apply(ctx)
				})),
			},
		},
	})
}

// tibaltWickedTormentorExile exiles the drafted card. An on-disk key:
// never renamed, never reused.
var tibaltWickedTormentorExile = effects.CardTail("spellbook/tibalt-wicked-tormentor-exile", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return ctx.Game.ExileCardKeyedForEffect(o.IDs[0], ctx.Tail(tibaltWickedTormentorMayCast))
})

// tibaltWickedTormentorMayCast is "Until end of turn, you may cast that
// card", on the object that reached exile. An on-disk key: never renamed,
// never reused.
var tibaltWickedTormentorMayCast = effects.CardTail("spellbook/tibalt-wicked-tormentor-may-cast", func(ctx *effects.Context, o game.TailOutcome) error {
	for _, id := range o.IDs {
		c, ok := ctx.Game.LookupCardForEffect(id)
		if !ok {
			continue
		}
		ctx.Game.GrantCastPermissionToCardsForEffect(game.CastPermission{
			Player:     ctx.Controller(),
			Zone:       game.ZoneExile,
			Duration:   ctx.Game.UntilEndOfTurnDuration(),
			CastOnly:   true,
			Source:     ctx.Source(),
			SourceName: "Tibalt, Wicked Tormentor",
			Label:      "Tibalt, Wicked Tormentor — you may cast " + c.Name + " this turn",
		}, []game.Card{c})
	}
	return nil
})

// tibaltWickedTormentorAsk asks the target's controller.
func tibaltWickedTormentorAsk(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		c, ok := g.LookupCardForEffect(t.ID)
		if !ok {
			return nil
		}
		return g.QueuePayUnlessPromptKeyedForEffect(game.PayUnlessKeyedPrompt{
			Chooser:  c.Controller,
			Source:   ctx.Source(),
			Cost:     "Have Tibalt, Wicked Tormentor deal 4 damage to you",
			Question: "Tibalt, Wicked Tormentor — take 4 damage, or " + c.PublicName() + " is dealt 4 damage?",
			Action:   &game.PayAction{Kind: game.PayActionDamage, Count: 4},
			Then:     tibaltWickedTormentorAnswer,
			Carry:    []uuid.UUID{ctx.Controller()},
			Asked:    game.NewAskedItem(item),
		})
	}
	return nil
}

// tibaltWickedTormentorAnswer is both branches: taking the damage lets
// Tibalt's controller discard a card to draw one; declining deals 4 damage
// to the target. An on-disk key: never renamed, never reused.
var tibaltWickedTormentorAnswer = effects.PayUnlessBranches("pay-unless/tibalt-wicked-tormentor",
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		return effects.B39MayDiscardThenDraw(1, false, "Tibalt, Wicked Tormentor — you may discard a card. If you do, draw a card", effects.DrawOneIfDiscarded)(ctx)
	},
	func(ctx *effects.Context, _ game.PayUnlessAnswer) error {
		for _, t := range ctx.LegalTargets() {
			if t.Kind == game.TargetCard {
				return effects.DealDamage{Source: ctx.Source(), Target: t.ID, Amount: 4}.Apply(ctx)
			}
		}
		return nil
	})
