package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Nightshade Schemers — Creature — Faerie Wizard {4}{B}, 3/2 (Morningtide, #5592):
//
//	"Flying
//	 Kinship — At the beginning of your upkeep, you may look at the top card of
//	 your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, each opponent loses 2 life."
//
// Kinship is OldD059Kinship; the reward is the shared each-opponent life loss.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "fd7b0b56-2f55-4933-bedc-e7711dbdd556",
		Name:            "Nightshade Schemers",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.OldD059Kinship("Nightshade Schemers", "may/old-d059-nightshade-schemers-reveal", func(ctx *effects.Context) error {
				return effects.EachOpponentLosesLife{N: 2}.Apply(ctx)
			}),
		},
	})
}
