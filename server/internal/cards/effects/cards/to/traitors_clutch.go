package cardsto

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Traitor's Clutch — Instant {4}{B} (Time Spiral, #5596):
//
//	"Target creature gets +1/+0, becomes black, and gains shadow until end of
//	 turn. (It can block or be blocked by only creatures with shadow.)
//	 Flashback {1}{B}"
//
// One scoped effect for the +1/+0 and the colour, and one keyword grant, all
// until end of turn (Defiling Tears' and Shadow Rift's shapes).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "64296644-70f3-4698-923f-0794fe5d0d2b",
		Name:             "Traitor's Clutch",
		Completeness:     effects.CompletenessFull,
		Targets:          effects.TargetCreature("target creature"),
		CastableZones:    []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{effects.Flashback("{1}{B}")},
		Purpose: game.Purpose{
			Answers: game.AnswerCombatGrant,
			Targets: game.ForTargets(effects.BenefitUntilEOT(0, 1, 0, "shadow")),
		},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			if err := (effects.ScopedEffectFor{
				Target:   id,
				Mods:     []game.Mod{game.SetColorsMod(ctx.TextColor("B")), game.ModifyPTMod(1, 0)},
				Duration: effects.DurationUntilEndOfTurn(ctx),
				Label:    "Traitor's Clutch — black, +1/+0",
			}).Apply(ctx); err != nil {
				return err
			}
			return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"shadow"}, Label: "Traitor's Clutch — shadow until end of turn"}.Apply(ctx)
		},
	})
}
