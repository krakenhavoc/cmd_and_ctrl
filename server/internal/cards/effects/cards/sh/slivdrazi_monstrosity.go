package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Slivdrazi Monstrosity — Legendary Creature — Sliver Eldrazi {C}{W}{U}{B}{R}{G}, 8/8 (Mystery
// Booster 2 playtest, S82 gap7 batch f042, #6479):
//
//	"Eldrazi you control are Slivers in addition to their other types.
//	 Slivers you control have devoid and annihilator 1.
//	 {3}: Create a 1/1 colorless Eldrazi Sliver creature token. It has "Sacrifice this creature:
//	 Add {C}.""
//
// Three statics and an activated ability. The type grant is layer 4 (March of the World Ooze's
// shape), the two keywords a Sliver lord's layer-6 grant, and devoid a layer-5 "colorless" over the
// same Slivers (a granted devoid makes the object colorless, CR 702.114a); the layers run in order,
// so an Eldrazi that has just become a Sliver is a Sliver for the grants that follow. The token is
// Eldrazi Spawn's mana ability on a 1/1 Eldrazi Sliver, itself a Sliver, so it has annihilator.
//
// No simplification.
func init() {
	slivers := effects.TribeFilter{Tribes: []string{"Sliver"}, YoursOnly: true}
	eldrazi := effects.TribeFilter{Tribes: []string{"Eldrazi"}, YoursOnly: true}
	effects.Register(effects.Spec{
		OracleID:     "59ed4021-bc4b-42ba-944d-78fb7bd94fa1",
		Name:         "Slivdrazi Monstrosity",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			{
				Label:     "Eldrazi you control are Slivers in addition to their other types.",
				Layer:     game.Layer4Type,
				AppliesTo: eldrazi.Matches,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, source *game.Card) {
					sliver := source.TextSubtype("Sliver")
					for _, s := range c.Subtypes {
						if effects.EqualFoldASCIIEffects(s, sliver) {
							return
						}
					}
					c.Subtypes = append(c.Subtypes, sliver)
				},
			},
			{
				Label:     "Slivers you control have devoid.",
				Layer:     game.Layer5Color,
				AppliesTo: slivers.Matches,
				Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
					c.Colors = nil
				},
			},
			effects.TribalKeywordGrant(slivers, game.KeywordDevoid),
			effects.TribalKeywordGrant(slivers, "annihilator 1"),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: Create a 1/1 colorless Eldrazi Sliver creature token. It has \"Sacrifice this creature: Add {C}.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerMakesBlocker},
			Cost:    effects.ManaCost("{3}"),
			Effect:  effects.Do(effects.CreateToken{Template: effects.OldF042EldraziSliverToken(), N: 1}),
		}},
	})
}
