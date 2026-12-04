package cardsr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Rare-B-Gone — Sorcery {2}{B}{R} (Unhinged, #6479 f163):
//
//	"Each player sacrifices all permanents that are rare or mythic rare, then
//	 each player reveals their hand and discards all cards that are rare or
//	 mythic rare."
//
// Rarity is a fact of the card's printing (game.PrintedFacts, S7-10), not a
// characteristic: a token, a copy and a card with no printing are neither.
// The sacrifice is one simultaneous event over every player; the reveal and
// discard follow it in APNAP order, the second instruction waiting for a
// prompt the first asked (CR 608.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9856a5f8-88bf-43cd-9527-8fd1d9b0101f",
		Name:         "Rare-B-Gone",
		Completeness: effects.CompletenessFull,
		// Only rare and mythic rare permanents go.
		Purpose:   game.Purpose{Sweep: game.Sweep{Matches: game.SweepAllPermanents, How: game.SweepSacrifice, Partial: true}},
		OnResolve: effects.ResolveSteps(rareBGoneSteps),
	})
}

var rareBGoneSteps = effects.RegisterThenSteps("steps/rare-b-gone",
	effects.Instruction(func(ctx *effects.Context) error {
		var doomed []uuid.UUID
		for _, c := range ctx.Game.Battlefield.Cards {
			if effects.PrintedRareOrMythic(c) {
				doomed = append(doomed, c.InstanceID)
			}
		}
		if len(doomed) == 0 {
			return nil
		}
		return ctx.Game.SacrificeAllKeyedForEffect(ctx.Source(), doomed, game.KeyedTail{})
	}),
	effects.Instruction(func(ctx *effects.Context) error {
		return effects.EachPlayerRevealsHandAndDiscardsMatching(ctx, effects.PrintedRareOrMythic)
	}),
)
