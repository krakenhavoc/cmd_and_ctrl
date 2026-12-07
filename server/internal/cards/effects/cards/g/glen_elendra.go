package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glen Elendra — Plane — Lorwyn (Planechase, S82 seam S8-08, #6479):
//
//	"At end of combat, you may exchange control of target creature you
//	 control that dealt combat damage to a player this combat and target
//	 creature that player controls.
//	 Whenever chaos ensues, gain control of target creature you own."
//
// A plane (ADR 0216 slice 4). The end-of-combat trigger fires in every
// combat's end of combat step; the planar controller targets a creature they
// control that dealt combat damage to a player in THIS combat phase (a record
// per combat phase, so an earlier combat of the turn does not count), and a
// creature controlled by the player that creature hit
// (ControlledByThePlayerItDamagedThisCombat). With no such pair the ability
// is removed (CR 603.3d). The "you may" is asked as it resolves (CR 603.5);
// if either target is illegal by then, nothing is exchanged (CR 701.12a).
// The exchange and the chaos ability's control change have no duration (CR
// 611.2a), so they outlive the plane.
//
// No simplification.
const glenElendraName = "Glen Elendra"

func init() {
	effects.Register(effects.Spec{
		OracleID:     "662e5245-73e4-49ba-aece-c73f1bea7b6a",
		Name:         glenElendraName,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.Targeting(
				effects.AtEachStep(game.StepEndCombat, glenElendraName+" — you may exchange control of target creature you control that dealt combat damage to a player this combat and target creature that player controls",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						ts := ctx.LegalTargets()
						if len(ts) != 2 {
							return nil
						}
						return effects.ExchangeControl{A: ts[0].ID, B: ts[1].ID, Label: glenElendraName + " — exchange control"}.Apply(ctx)
					}),
				effects.Clauses(
					effects.TargetCreature("target creature you control that dealt combat damage to a player this combat", effects.YouControl(), effects.DealtCombatDamageToAPlayerThisCombat()),
					effects.ControlledByThePlayerItDamagedThisCombat(0, effects.TargetCreature("target creature that player controls")))),
				glenElendraName+" — exchange control of those creatures?"),
			effects.Targeting(
				effects.WheneverChaosEnsues(glenElendraName+" — gain control of target creature you own",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						t, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						return effects.GainControl{Target: t, Duration: game.IndefiniteDuration(), Label: glenElendraName + " — gain control"}.Apply(ctx)
					}),
				effects.TargetCreature("target creature you own", effects.YouOwn())),
		},
	})
}
