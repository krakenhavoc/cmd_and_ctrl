package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Howling Gale — Instant {1}{G} (Odyssey, S82 gap batch d015, #5613):
//
//	"Howling Gale deals 1 damage to each creature with flying and each player.
//	 Flashback {1}{G}"
//
// Whirling Catapult's damage to each flier and each player, dealt as one
// damage instance by the spell, and Earth Rift's flashback from the graveyard.
// The fliers are read as it resolves.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "06118cec-ae63-4720-988d-df9cc15ccfab",
		Name:             "Howling Gale",
		Completeness:     effects.CompletenessFull,
		Purpose:          effects.WithAnswers(game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1, Partial: true, OnlyKeyword: "flying"}}, game.AnswerRemove),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{1}{G}")},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.ThisDealsDamageToEachCreatureMatchingAndEachPlayer(effects.HasKeyword("flying"), 1)(ctx.Game, item)
		},
	})
}
