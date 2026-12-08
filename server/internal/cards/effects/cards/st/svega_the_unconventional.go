package cardsst

import (
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Svega, the Unconventional — Legendary Planeswalker — Svega {1}{G}{W}{U},
// loyalty 3 (MagicCon playtest):
//
//		"Landfall — Whenever a land enters under your control, put a loyalty
//		 counter on target planeswalker.
//		 −2: For each planeswalker type among planeswalkers you control, create
//		 a 1/1 Attendee creature token that's all colors.
//		 −X: Choose an Elspeth, Teferi, Liliana, Chandra, or Garruk
//		 planeswalker card name with mana value X. Create a copy of the card
//		 with the chosen name. You may cast the copy without paying its mana
//		 cost.
//		 Svega can be your commander."
//
//	  - The Attendee is a token the text describes in full (S82 seams S8-36
//	    and S9-01, Q18 (a)): a 1/1 Attendee creature of all five colours.
//	  - A planeswalker type is a subtype a planeswalker has (CR 205.3j: they
//	    have their own set). Counted as the ability resolves, distinct, among
//	    the planeswalkers you control, read through the layers: each of CR
//	    205.3j's types they have, and each subtype printed on their type
//	    lines that is not a creature or land type (Svega's own "Svega").
//	  - The −X is a loyalty cost of X (LoyaltyMinusX). The name is chosen as
//	    it resolves among the catalog's planeswalker cards with mana value X
//	    and one of the five subtypes (S8-03's closed card-name prompt, the
//	    owner's Q2 a); the copy is made outside the game and its free cast
//	    offered during the resolution (CR 707.12); one not cast ceases to
//	    exist.
//	  - "Can be your commander" is the deck checker's (S8-14).
//
// No simplification.
func init() {
	const oracle = "fe68fca9-7975-4ad6-a49e-1ed78b815511"
	attendee := effects.SelfDefinedTokenRow("1/1 white and blue and black and red and green Attendee", oracle)
	effects.Register(effects.Spec{
		OracleID:        oracle,
		Name:            "Svega, the Unconventional",
		Completeness:    effects.CompletenessFull,
		XMatters:        true,
		StartingLoyalty: 3,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Landfall("Landfall — Svega, the Unconventional — put a loyalty counter on target planeswalker",
				effects.PutALoyaltyCounterOnTheTarget),
				effects.TargetPermanent("target planeswalker", effects.Planeswalker())),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "−2: For each planeswalker type among planeswalkers you control, create a 1/1 Attendee creature token that's all colors.",
				Cost:    effects.LoyaltyCost(-2),
				Purpose: game.Purpose{Tokens: 1},
				Effect: func(g *game.Game, item *game.StackItem) error {
					n := len(SvegaPlaneswalkerTypesControlledBy(g, item.Controller))
					if n == 0 {
						return nil
					}
					return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(attendee), n)
				},
			},
			{
				Label: "−X: Choose an Elspeth, Teferi, Liliana, Chandra, or Garruk planeswalker card name with mana value X. Create a copy of the card with the chosen name. You may cast the copy without paying its mana cost.",
				Cost:  effects.LoyaltyMinusX(),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					x := ctx.X()
					names := svegaNames(x)
					if len(names) == 0 {
						return nil
					}
					g.QueueCatalogCardNameChoiceKeyedForEffect(ctx.Controller(), ctx.Source(),
						"Svega, the Unconventional — choose an Elspeth, Teferi, Liliana, Chandra, or Garruk planeswalker card name with mana value X",
						names, ctx.Tail(svegaNamed))
					return nil
				},
			},
		},
	})
}

// svegaSubtypes are the five planeswalker types the −X names.
var svegaSubtypes = []string{"Elspeth", "Teferi", "Liliana", "Chandra", "Garruk"}

// svegaNames is every catalog planeswalker card name with mana value x and
// one of svegaSubtypes, sorted and without repeats.
func svegaNames(x int) []string {
	seen := map[string]bool{}
	var out []string
	for _, sub := range svegaSubtypes {
		for _, n := range game.CatalogCardNamesForEffect(game.CatalogCardFilter{CardType: "planeswalker", Subtype: sub, ManaValue: x, HasManaValue: true}) {
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	sort.Strings(out)
	return out
}

// svegaNamed copies the card with the chosen name (the tail's Word, one of
// the closed list the prompt offered) and offers its free cast. An on-disk
// key: never renamed, never reused.
var svegaNamed = effects.CardTail("card-name/svega-copy", func(ctx *effects.Context, o game.TailOutcome) error {
	t, found := effects.CatalogTemplateNamed(o.Tail.Word, game.CatalogCardFilter{CardType: "planeswalker"})
	if !found {
		return nil
	}
	effects.CopyCatalogCardsAndOfferCast(ctx, []game.Card{t}, true, 0)
	return nil
})

// SvegaPlaneswalkerTypesControlledBy is the set of planeswalker types
// among the planeswalkers `player` controls (Svega's −2), read through the
// layers: CR 205.3j's types they have, and any subtype printed on their
// type lines that is neither a creature nor a land type.
func SvegaPlaneswalkerTypesControlledBy(g *game.Game, player uuid.UUID) map[string]bool {
	out := map[string]bool{}
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller != player || !c.IsPlaneswalker() {
			continue
		}
		candidates := game.PlaneswalkerTypes()
		if i := strings.Index(c.TypeLine, "—"); i >= 0 {
			for _, s := range strings.Fields(c.TypeLine[i+len("—"):]) {
				if !game.IsCreatureType(s) && !game.IsLandType(s) {
					candidates = append(candidates, s)
				}
			}
		}
		for _, s := range candidates {
			if c.HasSubtype(s) {
				out[s] = true
			}
		}
	}
	return out
}
