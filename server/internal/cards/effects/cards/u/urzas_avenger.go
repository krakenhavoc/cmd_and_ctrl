package cardsu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Urza's Avenger — Artifact Creature — Shapeshifter {6}, 4/4 (Antiquities, S82 OLD b887, #5640):
//
//	"{0}: This creature gets -1/-1 and gains your choice of banding, flying, first strike, or trample
//	 until end of turn."
//
// The shrink happens as the ability resolves, then the keyword is chosen; both last until end of turn
// and may be repeated for the same keyword (CR 702.22 banding is the engine's, ADR 0224).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1cfeb5c4-a2d0-4872-a907-a6d484be85a5",
		Name:         "Urza's Avenger",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{0}: This creature gets -1/-1 and gains your choice of banding, flying, first strike, or trample until end of turn.",
			Purpose: effects.GrantsOneOf(game.Purpose{Answers: game.AnswerCombatGrant}, -1, -1, effects.OldB887AvengerKeywords...),
			Cost:    effects.ManaCost("{0}"),
			Effect:  effects.OldB887UrzasAvengerResolve,
		}},
	})
}
