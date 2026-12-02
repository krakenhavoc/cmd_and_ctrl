package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Flash of Defiance — Sorcery {1}{R} (Torment, S82 gap d003, #5612):
//
//	"Green creatures and white creatures can't block this turn.
//	 Flashback—{1}{R}, Pay 3 life"
//
// Ruthless Invasion's query-filtered "can't block" scope (read live until cleanup,
// so a creature that arrives later this turn is judged as blockers are declared),
// with Spirit Flare's flashback that also pays life.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "9f66855d-3ae8-4163-a5f1-aa23a9cd06a5",
		Name:             "Flash of Defiance",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Answers: game.AnswerCombatGrant},
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.TorB1FlashbackPayingLife("{1}{R}", 3)},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.RestrictUntilEOT{
				Scope:        game.ScopeCreaturesMatching,
				Restrictions: game.CantBlock,
				Queries:      []game.PermanentQuery{{Types: []string{"creature"}, Colors: []string{"G", "W"}}},
				Label:        "Flash of Defiance — green creatures and white creatures can't block",
			}.Apply(ctx)
		},
	})
}
