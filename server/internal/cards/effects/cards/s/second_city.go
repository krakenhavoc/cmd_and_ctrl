package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Second City — Land — Town (Store Championship 2025 playtest promo):
//
//		"{T}: Add {C}.
//		 {T}: Add one mana of any color. Spend this mana only to cast your
//		 second spell in a turn. When that mana is spent, create a Deep Dish
//		 Pizza token. (It's a Food artifact with "{3}, {T}, Sacrifice this
//		 token: You gain 3 life and draw a card.")"
//
//	  - "Your second spell in a turn" is the spend restriction
//	    game.ManaRestrictSecondSpellThisTurn (S82 seam S9-01): the cast is
//	    its payer's second spell this turn counting it
//	    (ManaSpendContext.SpellNumber, from the turn's cast tally, CR 601.2i).
//	    Mana spent to help another player cast (assist) is not "your" spell
//	    and is refused.
//	  - "When that mana is spent" is a spend rider (WhenManaSpent): the
//	    trigger goes on the stack above the spell.
//	  - Deep Dish Pizza is a token the text describes in full (S82 seams
//	    S8-36 and S9-01, Q18 (a)): a colorless Food artifact named Deep Dish
//	    Pizza with that one ability.
//
// No simplification.
func init() {
	const oracle = "ee164c25-aab0-4568-9be7-1c26fb401ccd"
	pizza := effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
		Slug: "second-city-deep-dish-pizza",
		Card: game.Card{Name: "Deep Dish Pizza", TypeLine: "Token Artifact — Food"},
		Text: "{3}, {T}, Sacrifice this token: You gain 3 life and draw a card.",
		Activated: effects.ActivatedShapes([]effects.ActivatedAbility{{
			Label:   "{3}, {T}, Sacrifice this token: You gain 3 life and draw a card.",
			Cost:    game.AbilityCost{Mana: "{3}", Tap: true, SacrificeSelf: true},
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  effects.Do(effects.GainLife{Amount: 3}, effects.DrawCards{N: 1}),
		}}),
	})
	effects.Register(effects.Spec{
		OracleID:       oracle,
		Name:           "Second City",
		ReadsManaSpent: game.ReadsPoolManaOnly,
		Completeness:   effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{
			{Cost: effects.ManaAbilityCost{Tap: true}, Produced: "{C}", Label: "{T}: Add {C}."},
			{
				Cost:         effects.ManaAbilityCost{Tap: true},
				Produced:     "{W|U|B|R|G}",
				Label:        "{T}: Add one mana of any color. Spend this mana only to cast your second spell in a turn.",
				Restrictions: []string{game.ManaRestrictCast, game.ManaRestrictSecondSpellThisTurn},
				SpendRiders: []game.ManaSpendRider{effects.WhenManaSpent("Second City", game.ManaSpendTrigger{
					Label: "Second City — create a Deep Dish Pizza token",
					Effect: func(g *game.Game, item *game.StackItem) error {
						return g.CreateTokenForEffect(item.Controller, effects.NewContext(g, item).TextToken(pizza), 1)
					},
				}, game.ManaRestrictCast)},
			},
		},
	})
}
