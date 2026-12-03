package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Believe in the Cleave — Instant {3}{R} (Unknown Event, S82 gap batch f052,
// #6479):
//
//	"Believe in the Cleave costs {1} less to cast for each attacking creature
//	 you control.
//	 Target creature gets +1/+1 and gains double strike and trample until end of
//	 turn."
//
// Embercleave's reduction (CR 601.2f: {1} off per attacking creature its
// caster controls as the cost is determined) and a two-part until-end-of-turn
// effect on one target (CR 611.2c): the +1/+1 and the two keywords, both locked
// to the creature chosen.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd310fa1-02e0-4c39-a1ae-7bb0ed42bc1e",
		Name:         "Believe in the Cleave",
		Completeness: effects.CompletenessFull,
		Purpose:      believeInTheCleavePurpose(),
		SelfCostModifiers: []game.CostModifier{
			effects.CostsLessEach(effects.PermanentsYouControl(effects.AttackingCreature()),
				"This spell costs {1} less to cast for each attacking creature you control."),
		},
		Targets: effects.TargetCreature("target creature"),
		OnResolve: effects.ResolveSteps(
			effects.Instruction(func(ctx *effects.Context) error {
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard || !effects.OnBattlefield(ctx.Game, t.ID) {
					return nil
				}
				return effects.BoostUntilEOT{Target: t.ID, Power: 1, Toughness: 1, Label: "Believe in the Cleave — +1/+1"}.Apply(ctx)
			}),
			effects.Instruction(func(ctx *effects.Context) error {
				t, ok := ctx.ClauseTarget(0)
				if !ok || t.Kind != game.TargetCard || !effects.OnBattlefield(ctx.Game, t.ID) {
					return nil
				}
				return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"double strike", "trample"}, Label: "Believe in the Cleave — double strike and trample"}.Apply(ctx)
			}),
		),
	})
}

// believeInTheCleavePurpose is the pump and combat grant it is, with its target
// entry saying the change is a benefit until end of turn (#4312).
func believeInTheCleavePurpose() game.Purpose {
	p := effects.ForTargets(game.TargetPurpose{Slot: 0, UntilEndOfTurn: game.TargetBenefit})
	p.Answers = game.AnswerPump | game.AnswerCombatGrant
	return p
}
