package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sporoloth Ancient — Creature — Fungus {3}{G}{G}, 4/4 (Future Sight, #5594):
//
//	"At the beginning of your upkeep, put a spore counter on this creature.
//	 Creatures you control have "Remove two spore counters from this creature:
//	 Create a 1/1 green Saproling creature token.""
//
// Thallid's spore upkeep, and the Saproling ability granted to every creature
// you control (ADR 0093): each of them pays its own two spore counters, so
// only a creature that has spore counters can use it (the Ancient, or another
// creature carrying some), and the Saproling is made by the controller of the
// creature that paid.
//
// No simplification.
func init() {
	const grant = "sporoloth-ancient/saproling"
	const text = "Remove two spore counters from this creature: Create a 1/1 green Saproling creature token."
	effects.Register(effects.Spec{
		OracleID:     "071e15b5-6d21-4695-9ad0-69f40eb8f4ef",
		Name:         "Sporoloth Ancient",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{effects.S82OldB853SporeUpkeep("Sporoloth Ancient")},
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   text,
				Purpose: game.Purpose{Tokens: 1, Answers: game.AnswerValue},
				Cost:    effects.RemoveCountersFromThis(effects.S82OldB853SporeCounter, 2),
				Effect: func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					return effects.CreateToken{Controller: ctx.Controller(), Template: effects.TokenCard("1/1 green Saproling"), N: 1}.Apply(ctx)
				},
			}},
			Text: text,
		}},
		Static: []game.StaticAbility{effects.GrantAbilities(effects.B16CreaturesYouControl, grant)},
	})
}
