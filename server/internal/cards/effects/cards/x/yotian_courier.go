package cardsx

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Yotian Courier — Creature — Human Artificer {U}{R}, 2/2 (Alchemy: The
// Brothers' War; S8-27, #6479):
//
//	"Flying
//	 Whenever Yotian Courier attacks, choose one that wasn't chosen during
//	 your last combat —
//	 • Create a tapped Powerstone token.
//	 • Seek a nonland card with mana value equal to the number of
//	   Powerstones you control."
//
// The mode memory is game.ModeMemoryLastCombat (S8-27). The Powerstones are
// counted as the trigger resolves (CR 608.2h).
func init() {
	attack := effects.On(game.EventAttack, effects.Self,
		"Yotian Courier — choose one that wasn't chosen during your last combat",
		func(*game.Game, *game.StackItem) error { return nil })
	attack.Modes = effects.ChooseOneNotChosenDuringYourLastCombat(
		effects.ModeDoing("Create a tapped Powerstone token.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				return effects.CreateTokenAdvanced{Spec: effects.Token(effects.PowerstoneToken()).EntersTapped(), N: 1}.Apply(ctx)
			}),
		effects.ModeDoing("Seek a nonland card with mana value equal to the number of Powerstones you control.", nil,
			func(_ *game.StackItem, ctx *effects.Context, _ int) error {
				n := effects.CountYouControl(ctx, func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
					return c.HasSubtype("Powerstone")
				})
				g := ctx.Game
				return effects.Seek{N: 1, Match: func(c game.Card) bool {
					if c.IsLand() {
						return false
					}
					mv, ok := g.ManaValueForEffect(c)
					return ok && mv == n
				}}.Apply(ctx)
			}),
	)
	effects.Register(effects.Spec{
		OracleID:        "d5d719c0-d82c-4a84-a161-ebf66bd80f7a",
		Name:            "Yotian Courier",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered:       []game.TriggeredAbility{attack},
	})
}
