package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fast // Furious — split card, oracle 298a6369-1c1f-4d75-aa97-69c56323c122
// (Unknown Event, S82 gap7 batch f057, #6479):
//
//	Fast    — Instant {1}{R}: "Target creature gains haste until end of turn. It
//	          can't be blocked this turn except by Vehicles or by creatures with
//	          haste."
//	Furious — Instant {2}{R}: "Target creature gets +3/+0 until end of turn."
//	          Fuse (You may cast one or both halves of this card from your hand.)
//
// Both halves are ADR 0034 faces (Fast under the bare oracle ID, Furious under
// "#1"), as Wear // Tear; the fused cast is the engine's (CR 702.102). Fast's
// block rule is Gingerbrute's, with Vehicles as an allowed subtype next to
// hasty creatures: a Vehicle that has become a creature may block it (CR 509.1b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "298a6369-1c1f-4d75-aa97-69c56323c122",
		Name:         "Fast",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.CantBeBlockedUntilEOT(0, 0, 0)), game.AnswerCombatGrant),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"haste"}, Label: "Fast — haste"}).Apply(ctx); err != nil {
				return err
			}
			return effects.CantBeBlockedThisTurnExceptBy{
				Target: id, Keywords: []string{"haste"}, Subtypes: []string{"Vehicle"},
				Text: "Vehicles or creatures with haste", Label: "Fast — can't be blocked except by Vehicles or creatures with haste",
			}.Apply(ctx)
		},
	})
	effects.Register(effects.Spec{
		OracleID:     "298a6369-1c1f-4d75-aa97-69c56323c122#1",
		Name:         "Furious",
		Completeness: effects.CompletenessFull,
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 3, 0)), game.AnswerPump),
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.BoostUntilEOT{Target: id, Power: 3, Label: "Furious — +3/+0"}.Apply(ctx)
		},
	})
}
