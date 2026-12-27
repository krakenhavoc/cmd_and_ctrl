package cardsch

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Citadel Siege — Enchantment {2}{W}{W}:
//
//	"As this enchantment enters, choose Khans or Dragons.
//	 • Khans — At the beginning of combat on your turn, put two +1/+1
//	   counters on target creature you control.
//	 • Dragons — At the beginning of combat on each opponent's turn,
//	   tap target creature that player controls."
//
// A #1572 anchor-word card: each bullet is a beginning-of-combat
// trigger gated on its word (ADR 0071).
//
// "That player" in the Dragons line is the player the trigger's event
// names (CR 805.4d), read when the trigger goes on the stack and again
// as it resolves. An opponent with no creature drops the trigger with no
// prompt (CR 603.3d).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "40f66e21-5b60-4e42-927d-65397e7ad544",
		Name:         "Citadel Siege",
		Completeness: effects.CompletenessFull,
		AsEnters:     effects.ChooseOptionAsEnters("Citadel Siege", "Khans", "Dragons"),
		Triggered: []game.TriggeredAbility{
			effects.WhenChosen("Khans", effects.Targeting(
				effects.AtBeginningOfYourCombat("Citadel Siege — put two +1/+1 counters on target creature you control",
					citadelSiegeCounters),
				effects.TargetCreature("target creature you control", effects.YouControl()))),
			effects.WhenChosen("Dragons", effects.Targeting(
				effects.AtBeginningOfThatPlayersCombat(effects.ByAnOpponent,
					"Citadel Siege — tap target creature that player controls", effects.TapTheFirstLegalTarget),
				effects.ControlledByThatEventActor(effects.TargetCreature("target creature that player controls")))),
		},
	})
}

// citadelSiegeCounters is the Khans body.
func citadelSiegeCounters(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		return effects.AddCounter{Target: t.ID, Kind: "+1/+1", N: 2}.Apply(ctx)
	}
	return nil
}
