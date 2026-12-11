package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Repel Calamity — Instant {1}{W} (Secrets of Strixhaven Mystical Archive,
// #4834):
//
//	"Destroy target creature with power or toughness 4 or greater."
//
// Bring Down's clause with an either-or bound: the pick is a creature with
// power 4 or greater or toughness 4 or greater (PowerGE, ToughnessGE), read
// through the layers, at the cast and again as the spell resolves, so a
// creature shrunk below both numbers in response is an illegal target
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "ba58f508-8036-496c-8a2f-c1e410165e93",
		Name:         "Repel Calamity",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Targets: effects.TargetCreature("target creature with power or toughness 4 or greater",
			effects.Or(effects.PowerGE(4), effects.ToughnessGE(4))),
		OnResolve: effects.DestroyTheTargetPermanent,
	})
}
