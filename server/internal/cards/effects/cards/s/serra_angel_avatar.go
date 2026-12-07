package cardss

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Serra Angel Avatar — Vanguard (MTGO Vanguard, hand +0, life -1):
//
//	"Whenever you cast a spell, you gain 2 life."
//
// A trigger of a vanguard, working from its owner's command zone (CR 902.7,
// ADR 0232): any spell its owner casts, from any zone, and no one else's.
// The life is gained as the trigger resolves, so it still happens when the
// spell has been countered. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "4d9defdb-0a88-4dbb-ba3b-f5e05966ac62",
		Name:         "Serra Angel Avatar",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(nil, "Serra Angel Avatar — you gain 2 life",
				effects.Do(effects.GainLife{Amount: 2})),
		},
	})
}
