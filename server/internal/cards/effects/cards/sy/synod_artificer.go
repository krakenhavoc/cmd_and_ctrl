package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Synod Artificer — Creature — Vedalken Artificer {2}{U}, 1/2 (Darksteel, S82 OLD
// gap batch d068, #5605):
//
//	"{X}, {T}: Tap X target noncreature artifacts.
//	 {X}, {T}: Untap X target noncreature artifacts."
//
// Mishra's Helix's X-counted target clause (CountFromX) over noncreature artifacts,
// once for tapping and once for untapping, each target judged again as the ability
// resolves (CR 608.2b). X of zero targets nothing.
//
// No simplification.
func init() {
	noncreatureArtifacts := func() *game.TargetSpec {
		return effects.TargetsCountedByX(effects.TargetPermanent("X target noncreature artifacts", effects.And(effects.Artifact(), effects.Not(effects.Creature()))))
	}
	effects.Register(effects.Spec{
		OracleID:     "b93383ea-0206-43c4-908e-f424ef4523c3",
		Name:         "Synod Artificer",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			{
				Label:   "{X}, {T}: Tap X target noncreature artifacts.",
				Purpose: game.Purpose{Answers: game.AnswerRestrict},
				Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
				Targets: noncreatureArtifacts(),
				Effect:  effects.S82OldB726TapEachLegalTarget,
			},
			{
				Label:   "{X}, {T}: Untap X target noncreature artifacts.",
				Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
				Targets: noncreatureArtifacts(),
				Effect:  effects.UntapEachLegalTarget,
			},
		},
	})
}
