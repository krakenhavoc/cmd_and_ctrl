package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Sengir Nosferatu — Creature — Vampire {3}{B}{B}, 4/4 (Time Spiral, #5596):
//
//	"Flying
//	 {1}{B}, Exile this creature: Create a 1/2 black Bat creature token with
//	 flying. It has "{1}{B}, Sacrifice this token: Return an exiled card named
//	 Sengir Nosferatu to the battlefield under its owner's control.""
//
// The exile is part of the cost (CR 602.2b), so the Nosferatu is in exile when
// the Bat is made and a Bat can bring it back at once. The Bat is a printed
// token with its own ability (SengirNosferatuBatToken): sacrificing it returns
// a face-up exiled card with that name to the battlefield under its owner's
// control, the Bat's controller choosing if there are several, as a new object
// (CR 400.7), a card that is no longer there being left alone.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "2efdfcae-c3ad-4c6b-8a60-45a203bd14c6",
		Name:            "Sengir Nosferatu",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Activated: []effects.ActivatedAbility{{
			Label:   "{1}{B}, Exile this creature: Create a 1/2 black Bat creature token with flying. It has \"{1}{B}, Sacrifice this token: Return an exiled card named Sengir Nosferatu to the battlefield under its owner's control.\"",
			Purpose: game.Purpose{Tokens: 1, CreatureTokens: 1, Answers: game.AnswerSurvive},
			Cost:    effects.Plus(effects.ManaCost("{1}{B}"), effects.ExileThis()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.CreateToken{Controller: ctx.Controller(), Template: effects.SengirNosferatuBatToken(), N: 1}.Apply(ctx)
			},
		}},
	})
}
