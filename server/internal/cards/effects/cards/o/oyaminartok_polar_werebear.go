package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Oyaminartok, Polar Werebear — Legendary Creature — Giant Bear {2}{G}{G},
// 4/5 (Alchemy Horizons: Baldur's Gate, Arena; S82 gap7 batch f207, #6479):
//
//	"Oyaminartok, Polar Werebear has hexproof if it hasn't dealt damage yet.
//	 Whenever Oyaminartok deals combat damage to a player, create a Food
//	 token.
//	 {U}, Sacrifice a Food: Draft a card from Oyaminartok's spellbook. When
//	 you do, add {U}{U}{U}. Spend this mana only to cast blue creature
//	 spells."
//
// The hexproof exists until Card.DealtDamage is stamped (Karakyk Guardian's
// gate, game.HasntDealtDamage). The draft is the S7-18 seam (spellbooks.go);
// "when you do" is a reflexive trigger queued once the card has landed
// (CR 603.12), whose mana carries the restriction: only to cast a spell
// that is blue and a creature (CR 106.6).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "acd99f6d-31af-44d6-b176-235117227cae",
		Name:         "Oyaminartok, Polar Werebear",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Static: []game.StaticAbility{{
			Label:      "Has hexproof if it hasn't dealt damage yet.",
			Layer:      game.Layer6Ability,
			ActiveWhen: game.HasntDealtDamage(),
			AppliesTo:  effects.SelfOnly,
			Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
				effects.AppendKeywordsTo(c, []string{"hexproof"})
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.WheneverThisDealsCombatDamageToAPlayer("Oyaminartok, Polar Werebear — create a Food token",
				effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{U}, Sacrifice a Food: Draft a card from Oyaminartok's spellbook. When you do, add {U}{U}{U}. Spend this mana only to cast blue creature spells.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{U}"), game.AbilityCost{SacrificeOther: effects.SacrificeSpec("a Food", effects.HasSubtype("Food"))}),
			Effect: effects.Do(effects.DraftFromSpellbook{
				Book: effects.CheckSpellbook("Oyaminartok, Polar Werebear"), ThenTail: oyaminartokDrafted, Asked: true,
			}),
		}},
	})
}

// oyaminartokDrafted is "When you do", once the draft has landed. An
// on-disk key: never renamed, never reused.
var oyaminartokDrafted = effects.CardTail("spellbook/oyaminartok-drafted", func(ctx *effects.Context, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	return effects.ReflexiveTrigger{
		Label: "Oyaminartok, Polar Werebear — add {U}{U}{U}; spend this mana only to cast blue creature spells",
		Body:  oyaminartokManaBody,
	}.Apply(ctx)
})

// oyaminartokManaBody is the mana, restricted to blue creature spells.
var oyaminartokManaBody = game.ReflexiveBody("oyaminartok/mana", effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
	return effects.AddMana{
		Produced: "{U}{U}{U}",
		Restrictions: []string{
			effects.ManaRestrictCast, effects.ManaRestrictColor("U"), game.ManaRestrictType("creature"),
		},
	}.Apply(effects.NewContext(g, item))
}), nil)
