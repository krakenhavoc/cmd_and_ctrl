package cardsto

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Turn Against — Instant {4}{R} (Battle for Zendikar, #5547):
//
//	"Devoid (This card has no color.)
//	 Gain control of target creature until end of turn. Untap that
//	 creature. It gains haste until end of turn."
//
// Act of Treason at instant speed (threatenAndGrant): control until end
// of turn, the untap, then haste until end of turn, in that order.
// Devoid is the engine's colour-removing keyword (CR 702.114a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "634d6357-af76-4e25-8c63-81522bc726f5",
		Name:            "Turn Against",
		Purpose:         game.Purpose{Answers: game.AnswerRemove | game.AnswerCombatGrant, Targets: game.ForTargets(effects.ThreatensTarget(0))},
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDevoid},
		Targets:         effects.TargetCreature("target creature"),
		OnResolve: effects.ResolveSteps(effects.OnTheTargetCard(func(ctx *effects.Context, id uuid.UUID) error {
			return effects.ThreatenAndGrant(ctx, id, "Turn Against", "haste")
		})),
	})
}
