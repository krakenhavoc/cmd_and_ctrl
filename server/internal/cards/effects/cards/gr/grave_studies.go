package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Grave Studies — Instant {B}{G} (Alchemy):
//
//	"Conjure a card named Teacher's Pest onto the battlefield, then each
//	 player sacrifices a creature."
//
// In order: the Pest enters first, so it can be the creature its controller
// sacrifices. Each player chooses in APNAP order (CR 101.4). Teacher's Pest
// is a real conjured card (ADR 0099 amendment 2026-11-24).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b934806e-a3fa-47cb-9885-441c1b544eac",
		Name:         "Grave Studies",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerMakesBlocker},
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.Do(
				effects.CheckConjure("Grave Studies", effects.Conjure{Names: []string{"Teacher's Pest"}, Zone: game.ZoneBattlefield}),
				effects.EachPlayerSacrifices{Match: effects.Creature(), Label: "a creature"},
			)(ctx.Game, ctx.Item)
		},
	})
}
