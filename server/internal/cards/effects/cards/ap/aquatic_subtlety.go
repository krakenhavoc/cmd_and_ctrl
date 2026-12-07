package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Aquatic Subtlety — Sorcery {U}{U}{U} (Alchemy: Lorwyn Eclipsed, S82 GAP8
// g007, #6479):
//
//	"Draw two cards, then put two cards from your hand on the bottom of your
//	 library in any order. Blue creature cards in your hand perpetually gain
//	 'Evoke—Exile a blue card from your hand.'"
//
// The gained evoke is a bundle this card registers (ADR 0093), granted
// perpetually: the card's own alternative cost wherever it is cast from (S8-02,
// game/perpetual_self_costs.go), keyed game.GrantedAltCostEvoke so the
// creature cast for it is sacrificed as it enters (CR 702.74a), and paid by
// exiling another blue card from the hand. The hand is read after the cards go
// to the bottom.
//
// No simplification.
func init() {
	const key = "aquatic-subtlety/evoke"
	evoke := effects.EvokePitch(effects.CardInYourHand("a blue card from your hand", effects.OfColor("U")), "a blue card from your hand")
	evoke.Key = effects.GrantedAltCostEvoke
	effects.Register(effects.Spec{
		OracleID:     "1d6c031e-3693-482c-b9e3-f15cbc35897b",
		Name:         "Aquatic Subtlety",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Draws: 2},
		Grants: []effects.AbilityGrant{{
			Key:                  key,
			SelfAlternativeCosts: []game.GrantedAlternativeCost{{Offer: evoke}},
			Text:                 "Evoke—Exile a blue card from your hand.",
		}},
		OnResolve: effects.ResolveSteps(
			effects.DrawCards{N: 2},
			effects.Instruction(aquaticSubtletyBottom),
			effects.Instruction(aquaticSubtletyBottom),
			effects.Instruction(aquaticSubtletyGain),
		),
	})
}

// aquaticSubtletyBottom puts one card from the hand on the bottom; two in a
// row is "two cards … in any order".
func aquaticSubtletyBottom(ctx *effects.Context) error {
	return effects.RfPutCardFromHandOnBottom(ctx, "Aquatic Subtlety — put a card from your hand on the bottom of your library")
}

// aquaticSubtletyGain is the last sentence, after the cards are on the bottom.
func aquaticSubtletyGain(ctx *effects.Context) error {
	blue := ctx.TextColor("U")
	return effects.Gap8EachCardInHand(ctx, ctx.Controller(), func(c game.Card) bool {
		return c.IsCreature() && c.HasColor(blue)
	}, game.GrantAbilitiesMod("aquatic-subtlety/evoke"))
}
