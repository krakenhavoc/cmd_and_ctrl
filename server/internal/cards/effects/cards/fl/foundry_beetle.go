package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Foundry Beetle — Artifact Creature — Equipment Insect {1}{R}, 2/2
// (Alchemy: Kamigawa, S82 GAP7 f205, #6479):
//
//	"First strike
//	 Equipped creature has first strike.
//	 At the beginning of your upkeep, a random artifact card in your hand
//	 perpetually gains "This spell costs {1} less to cast."
//	 Reconfigure {R}"
//
// Reconfigure and the equipped grant are Bronzeplate Boar's. The card is
// chosen by the keyed pick stream among the artifact cards in your hand and
// gains S7-04's perpetual cost reduction; nothing happens with none.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "62b5090e-7899-492a-af63-5a5bd1e3068c",
		Name:            "Foundry Beetle",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"first strike"},
		Static:          []game.StaticAbility{effects.GrantToAttached("first strike")},
		Activated:       effects.Reconfigure("{R}"),
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Foundry Beetle — a random artifact card in your hand perpetually gains \"This spell costs {1} less to cast.\"",
				effects.Do(effects.Instruction(func(ctx *effects.Context) error {
					id := effects.RandomHandCard(ctx, ctx.Controller(), func(c game.Card) bool { return c.IsArtifact() })
					return effects.PerpetuallyModifyCard(ctx, id, game.PerpetualCostLessMod(1))
				}))),
		},
	})
}
