package cardshu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Item Crate — Artifact {2} (Unknown Event playtest):
//
//	"{1}, {T}, Sacrifice this artifact: Create a tapped colorless token at
//	 random with the listed name and ability.
//	 • Banana with "{T}, Sacrifice this token: Add {R} or {G}. You gain 2 life."
//	 • Shell with "{T}, Sacrifice this token: It deals 2 damage to any target."
//	 • Star with "{T}, Sacrifice this token: Target creature gains deathtouch
//	   and indestructible until end of turn."
//	 • Best Shell with "{T}, Sacrifice this token: Destroy target creature
//	   with the greatest power.""
//
// S82 seam S8-36 (#6479, Q18 (a), which names Item Crate's four): each
// token is exactly what the text gives — a name, no colour, no card type
// and the one ability — registered under its own token key
// (RegisterSelfDefinedToken). It enters tapped. The pick among the four
// is from the keyed random stream. The Banana's is a mana ability whose
// life gain is part of it (CR 605.1a); "the greatest power" is among every
// creature on the battlefield, ties included, as the ability is activated
// and as it resolves.
//
// No simplification.
func init() {
	const oracle = "9c56d72a-b9aa-4b9f-86e9-2d32c60add5e"
	sac := game.AbilityCost{Tap: true, SacrificeSelf: true}
	tokens := []game.Card{
		effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
			Slug: "item-crate-banana",
			Card: game.Card{Name: "Banana", TypeLine: "Token", Tapped: true},
			Text: "{T}, Sacrifice this token: Add {R} or {G}. You gain 2 life.",
			Mana: effects.ManaShapes([]effects.ManaAbility{{
				Label:    "{T}, Sacrifice this token: Add {R} or {G}. You gain 2 life.",
				Cost:     effects.ManaAbilityCost{Tap: true, Sacrifice: true},
				Produced: "{R|G}", GainLife: 2,
			}}),
		}),
		effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
			Slug: "item-crate-shell",
			Card: game.Card{Name: "Shell", TypeLine: "Token", Tapped: true},
			Text: "{T}, Sacrifice this token: It deals 2 damage to any target.",
			Activated: effects.ActivatedShapes([]effects.ActivatedAbility{{
				Label: "{T}, Sacrifice this token: It deals 2 damage to any target.", Cost: sac, Targets: effects.TargetAny(),
				Purpose: game.Purpose{Answers: game.AnswerRemove}, Effect: effects.DamageToFirstTarget(2),
			}}),
		}),
		effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
			Slug: "item-crate-star",
			Card: game.Card{Name: "Star", TypeLine: "Token", Tapped: true},
			Text: "{T}, Sacrifice this token: Target creature gains deathtouch and indestructible until end of turn.",
			Activated: effects.ActivatedShapes([]effects.ActivatedAbility{{
				Label: "{T}, Sacrifice this token: Target creature gains deathtouch and indestructible until end of turn.", Cost: sac,
				Targets: effects.TargetCreature("target creature"), Purpose: game.Purpose{Answers: game.AnswerSurvive | game.AnswerProtect},
				Effect: effects.FirstTargetGainsUntilEndOfTurn(0, "Star — deathtouch and indestructible until end of turn", "deathtouch", "indestructible"),
			}}),
		}),
		effects.RegisterSelfDefinedToken(oracle, effects.TokenTemplate{
			Slug: "item-crate-best-shell",
			Card: game.Card{Name: "Best Shell", TypeLine: "Token", Tapped: true},
			Text: "{T}, Sacrifice this token: Destroy target creature with the greatest power.",
			Activated: effects.ActivatedShapes([]effects.ActivatedAbility{{
				Label: "{T}, Sacrifice this token: Destroy target creature with the greatest power.", Cost: sac,
				Targets: effects.TargetCreature("target creature with the greatest power", func(g *game.Game, _ uuid.UUID, c game.Card) bool {
					return effects.GreatestPowerOnBattlefield(g, c.InstanceID)
				}),
				Purpose: game.Purpose{Answers: game.AnswerRemove}, Effect: effects.DestroyFirstLegalTarget,
			}}),
		}),
	}
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Item Crate",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}, {T}, Sacrifice this artifact: Create a tapped colorless token at random with the listed name and ability.",
			Cost:    game.AbilityCost{Mana: "{1}", Tap: true, SacrificeSelf: true},
			Purpose: game.Purpose{Answers: game.AnswerValue, Tokens: 1},
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				pick := tokens[g.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), len(tokens))]
				return g.CreateTokenForEffect(ctx.Controller(), ctx.TextToken(pick), 1)
			},
		}},
	})
}
