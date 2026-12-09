package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Center Soul — Instant {1}{W}:
//
//	"Target creature you control gains protection from the color of
//	 your choice until end of turn.
//	 Rebound (If you cast this spell from your hand, exile it as it
//	 resolves. At the beginning of your next upkeep, you may cast this
//	 card from exile without paying its mana cost.)"
//
// The colour is chosen as the spell resolves. Rebound is the engine's
// keyword (game/rebound.go, #1854).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "686b44ec-3446-4e1f-a15f-9d8557db6d70",
		Name:            "Center Soul",
		Purpose:         effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "protection")), game.AnswerProtect),
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordRebound},
		Targets:         effects.TargetCreature("target creature you control", effects.YouControl()),
		OnResolve:       effects.ProtectionFromAChosenColorForTheTarget("Center Soul"),
	})
}
