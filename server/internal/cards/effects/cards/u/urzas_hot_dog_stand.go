package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Urza's Hot Dog Stand — Artifact Land — Urza's Vehicle, 3/3 (Unknown Event,
// S82 gap8 g004, #6479):
//
//	"Hexproof from red
//	 {T}: Add {C}.
//	 {7}, {T}: Create two Food tokens named Hot Dog.
//	 Whenever you sacrifice a Hot Dog, create a Treasure token.
//	 Food Crew 2 (Tap two Foods you control: This Vehicle becomes an artifact
//	 creature until end of turn.)"
//
// A Hot Dog is a Food token (CR 111.10b) that is named Hot Dog: the rules define
// every other characteristic, so it is the Food template with a different name,
// and keeps Food's sacrifice-for-life ability. "Food Crew 2" is crew with its
// cost written out: tap two untapped Foods you control (not the {T} symbol, so a
// fresh Hot Dog pays it; the Stand is not a Food), then the Vehicle becomes an
// artifact creature until end of turn, as a crew ability resolves. The sacrifice
// trigger reads the sacrificed permanent's name as it was sacrificed, so any
// sacrificed Hot Dog counts, whoever's, so long as you sacrificed it.
//
// No simplification.
func init() {
	hotDogs := func(g *game.Game, item *game.StackItem) error {
		hotDog := effects.FoodToken()
		hotDog.Name = "Hot Dog"
		return effects.Do(effects.CreateToken{Template: effects.RuleDefinedToken(hotDog), N: 2})(g, item)
	}
	effects.Register(effects.Spec{
		OracleID:        "7eb14f19-0e53-4c1b-9edd-4fbe15198432",
		Name:            "Urza's Hot Dog Stand",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.HexproofFromColor("R")},
		ManaAbilities: []effects.ManaAbility{
			{Cost: effects.ManaAbilityCost{Tap: true}, Produced: "{C}", Label: "{T}: Add {C}."},
		},
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{7}, {T}: Create two Food tokens named Hot Dog.",
				Purpose: game.Purpose{Tokens: 2, Answers: game.AnswerValue},
				Cost:    effects.Plus(effects.ManaCost("{7}"), effects.TapCost()),
				Effect:  hotDogs,
			},
			{
				Label:   "Food Crew 2 (Tap two Foods you control: This Vehicle becomes an artifact creature until end of turn.)",
				Purpose: game.Purpose{Answers: game.AnswerAnimate, EmptyWhen: game.EmptyWithoutCombat},
				Cost: game.AbilityCost{TapOthers: &game.TapOthersCost{
					Count:  2,
					Filter: effects.TargetPermanent("two untapped Foods you control", effects.Subtype("Food")),
					Label:  "two untapped Foods you control",
				}},
				Effect: effects.CrewEffect("Urza's Hot Dog Stand"),
			},
		},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventSacrifice, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.Kind != game.EventSacrifice || ev.Actor != source.Controller {
					return false
				}
				c, ok := g.LookupCardForEffect(ev.CardID)
				return ok && game.PermanentHasName(c, "Hot Dog")
			}, "Urza's Hot Dog Stand — create a Treasure token",
				effects.Do(effects.CreateToken{Template: effects.RuleDefinedToken(effects.TreasureToken()), N: 1})),
		},
	})
}
