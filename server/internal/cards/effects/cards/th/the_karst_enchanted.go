package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Karst, Enchanted — Legendary Enchantment Creature — Elemental
// {2}{U}{G}, 4/4 (Unknown Event playtest card; S82 GAP9 S9-13, batch h023,
// #6479):
//
//	"{3}{U}, {T}, Sacrifice another creature: Search your library for up to
//	 four cards that don't share a mana value, power, toughness, or card
//	 type with each other. Target opponent chooses two of those cards. Put
//	 the chosen cards into your graveyard and the rest into your hand. Then
//	 shuffle."
//
// Gifts Ungiven's split on Ecological Appreciation's search:
//
//   - The search takes up to four cards (UpTo) under a set rule
//     (karstPairwiseDistinct): no two of them share a mana value, a power,
//     a toughness or a card type (CR 205.2a). A card with no power and
//     toughness (no printed P/T and not a creature) shares neither with
//     anything. The found cards stay in the library (HoldFound).
//   - They are not revealed: the target opponent is shown them
//     (ShowCardsToPlayerForEffect, a look granted to that one player) and
//     chooses two (RevealPick, clamped to what was found, CR 608.2's "as
//     much as possible").
//   - The chosen cards go to the graveyard and the rest to the hand, then
//     the library is shuffled, in the printed order.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     TheKarstEnchantedOracleID,
		Name:         "The Karst, Enchanted",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{U}, {T}, Sacrifice another creature: Search your library for up to four cards that don't share a mana value, power, toughness, or card type with each other. Target opponent chooses two of those cards. Put the chosen cards into your graveyard and the rest into your hand. Then shuffle.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet, Tutors: 2, SelfMillTutor: 2},
			Cost:    effects.Plus(effects.ManaCost("{3}{U}"), effects.TapCost(), effects.SacrificeAnotherN(1, "another creature", effects.Creature())),
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return g.SearchLibraryThenForEffect(game.SearchLibrarySpec{
					Player:    ctx.Controller(),
					Source:    ctx.Source(),
					Dest:      game.ZoneLibrary,
					HoldFound: true,
					Limit:     4,
					UpTo:      true,
					Rule:      karstPairwiseDistinct,
					Reason:    "The Karst, Enchanted — up to four cards that don't share a mana value, power, toughness, or card type with each other",
					ThenTail:  ctx.ItemTail(karstFound),
				})
			},
		}},
	})
}

// TheKarstEnchantedOracleID is the card's oracle_id.
const TheKarstEnchantedOracleID = "ea06229f-a3c4-473d-a707-2d7b3446a37a"

// karstPairwiseDistinct is the search's set rule. An on-disk key.
var karstPairwiseDistinct = game.RegisterSearchRule("search/the-karst-enchanted-pairwise-distinct",
	func(picked []game.Card, _ int) bool { return KarstPairwiseDistinct(picked) })

// KarstPairwiseDistinct reports whether no two of `cards` share a mana
// value, a power, a toughness or a card type.
func KarstPairwiseDistinct(cards []game.Card) bool {
	for i := range cards {
		for j := i + 1; j < len(cards); j++ {
			a, b := cards[i], cards[j]
			if a.ManaValue() == b.ManaValue() || effects.SharesACardType(a, b) {
				return false
			}
			if karstHasPT(a) && karstHasPT(b) && (a.PowerForComparison() == b.PowerForComparison() || a.Toughness == b.Toughness) {
				return false
			}
		}
	}
	return true
}

// karstHasPT: a creature card, or a card with a printed power or
// toughness (a Vehicle), has them; any other card has neither (CR 208.3).
func karstHasPT(c game.Card) bool {
	return c.IsCreature() || c.Power != 0 || c.Toughness != 0
}

// karstFound shows the found cards to the target opponent, who chooses
// two. An on-disk key.
var karstFound = effects.CardTail("the-karst-enchanted/found", func(ctx *effects.Context, o game.TailOutcome) error {
	opp := effects.OpponentTarget(ctx)
	if len(o.IDs) == 0 || opp == uuid.Nil {
		return karstSettle(ctx, nil, o.IDs)
	}
	ctx.Game.ShowCardsToPlayerForEffect(opp, o.IDs)
	return effects.RevealPick{
		Player:   opp,
		Owner:    ctx.Controller(),
		Question: "The Karst, Enchanted — choose two of these cards; they go to their owner's graveyard and the rest to their hand",
		Cards:    o.IDs,
		Min:      2,
		Max:      2,
		Keyed:    karstPicked,
	}.Apply(ctx)
})

var karstPicked = effects.RegisterRevealPick("choose-cards/the-karst-enchanted-split", func(ctx *effects.Context, picked, left []uuid.UUID, _ []int) error {
	return karstSettle(ctx, picked, left)
})

// karstSettle puts the chosen cards into the graveyard, then the rest into
// the hand, then shuffles.
func karstSettle(ctx *effects.Context, picked, left []uuid.UUID) error {
	tail := game.KeyedTail{Ref: karstToHand, Player: ctx.Controller(), Source: ctx.Source(), Carry: append([]uuid.UUID(nil), left...)}
	return ctx.Game.PutCardsIntoGraveyardKeyedForEffect(picked, tail)
}

var karstToHand = effects.CardTail("the-karst-enchanted/to-hand", func(ctx *effects.Context, o game.TailOutcome) error {
	tail := game.KeyedTail{Ref: karstShuffle, Player: ctx.Controller(), Source: ctx.Source()}
	return ctx.Game.TakeFromLibraryToHandKeyedForEffect(ctx.Controller(), o.Tail.Carry, tail)
})

var karstShuffle = effects.CardTail("the-karst-enchanted/shuffle", func(ctx *effects.Context, _ game.TailOutcome) error {
	return effects.ShuffleLibrary{Player: ctx.Controller()}.Apply(ctx)
})
