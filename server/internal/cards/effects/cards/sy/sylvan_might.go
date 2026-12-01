package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Sylvan Might — Instant {1}{G} (Eternal Masters, S82 gap batch c011, #5542):
//
//	"Target creature gets +2/+2 and gains trample until end of turn.
//	 Flashback {2}{G}{G}"
//
// Beast Attack's flashback (CR 702.34) over a pump spell: cast from the
// graveyard for the flashback cost, it is exiled instead of going back (CR
// 702.34a). A target that is no longer legal gets nothing (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "c8187c8d-23fa-436f-9efa-ea4cb80cdc08",
		Name:             "Sylvan Might",
		Completeness:     effects.CompletenessFull,
		Purpose:          game.Purpose{Answers: game.AnswerPump | game.AnswerCombatGrant, Targets: game.ForTargets(effects.BenefitUntilEOT(0, 2, 2, "trample"))},
		Targets:          effects.TargetCreature("target creature"),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{2}{G}{G}")},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.BoostUntilEOT{Target: id, Power: 2, Toughness: 2, Label: "Sylvan Might — +2/+2"}).Apply(ctx); err != nil {
				return err
			}
			return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Sylvan Might — trample"}.Apply(ctx)
		},
	})
}
