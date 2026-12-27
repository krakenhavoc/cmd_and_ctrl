package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Glass-Cast Heart — Artifact {2}{B} (Commander, #5368):
//
//	"Whenever one or more Vampires you control attack, create a Blood
//	 token.
//	 {B}, {T}, Pay 1 life: Create a 1/1 white and black Vampire creature
//	 token with lifelink.
//	 {B}{B}, {T}, Sacrifice this artifact and thirteen Blood tokens: Each
//	 opponent loses 13 life and you gain 13 life."
//
// The attack trigger is General Kreat's shape: once per declaration
// (OncePerBatch) however many Vampires attack, for attackers read
// through the layers (a changeling is a Vampire). The second ability's
// costs are mana, {T} and life (CR 119.4). The third sacrifices the
// Heart and thirteen Blood tokens as costs (CR 602.2b): the cost is
// refused with fewer than thirteen Blood tokens, and the drain is
// unconditional once paid — every opponent loses 13, then you gain 13.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "3edd6272-20fa-4c3a-bf34-2f253cc8ac9e",
		Name:         "Glass-Cast Heart",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.OncePerBatch(effects.On(game.EventAttack, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				return effects.B21CreatureOfSubtypeYouControlAttacked(ev, source, g, "Vampire")
			}, "Glass-Cast Heart — create a Blood token",
				effects.Do(effects.CreateToken{Template: effects.BloodToken(), N: 1}))),
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{B}, {T}, Pay 1 life: Create a 1/1 white and black Vampire creature token with lifelink.",
				Purpose: game.Purpose{Answers: game.AnswerMakesBlocker, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 1, CreatureTokenToughness: 1, CreatureTokenKeywords: "lifelink"},
				Cost:    effects.Plus(effects.ManaCost("{B}"), effects.TapCost(), effects.PayLife(1)),
				Effect:  effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 white and black Vampire with lifelink"), N: 1}),
			},
			{
				Label:   "{B}{B}, {T}, Sacrifice this artifact and thirteen Blood tokens: Each opponent loses 13 life and you gain 13 life.",
				Purpose: game.Purpose{Answers: game.AnswerValue, LifeGain: 13},
				Cost: effects.Plus(effects.ManaCost("{B}{B}"), effects.TapCost(), effects.SacrificeThis(),
					effects.SacrificeN(13, "thirteen Blood tokens", effects.HasSubtype("Blood"), effects.IsTokenPredicate())),
				Effect: effects.Do(effects.EachOpponentLosesLife{N: 13}, effects.GainLife{Amount: 13}),
			},
		},
	})
}
