package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Know Evil — Scheme (Archenemy: Nicol Bolas, GAP7 batch f223, seam S7-19,
// #6479):
//
//	"When you set this scheme in motion, until your next turn, up to one target
//	 opponent can't attack with creatures, up to one target opponent can't cast
//	 creature spells, and up to one target opponent can't cast noncreature
//	 spells. You can't choose any player as a target more than once."
//
// Three optional target clauses, each an opponent, distinct from the ones
// before it (CR 115.3). As the ability resolves the first target's creatures
// can't attack any other player or their permanents, the second can't cast
// creature spells and the third can't cast noncreature spells, each until the
// archenemy's next turn begins (CR 611.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b7eff724-6dd6-4a9f-9e2b-e3a3d85c7d09",
		Name:         "Know Evil",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenYouSetThisSchemeInMotion("Know Evil — until your next turn, up to one target opponent can't attack, up to one can't cast creature spells, up to one can't cast noncreature spells",
				knowEvilResolve),
				effects.Clauses(
					effects.TargetPlayer("up to one target opponent (can't attack with creatures)", effects.Opponent()).WithCount(0, 1),
					effects.Distinct(effects.TargetPlayer("up to one target opponent (can't cast creature spells)", effects.Opponent()).WithCount(0, 1)),
					effects.Distinct(effects.TargetPlayer("up to one target opponent (can't cast noncreature spells)", effects.Opponent()).WithCount(0, 1)),
				)),
		},
	})
}

func knowEvilResolve(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	you := ctx.Controller()
	until := effects.DurationUntilYourNextTurn(ctx, you)
	if t, ok := ctx.ClauseTarget(0); ok && t.Kind == game.TargetPlayer {
		for _, p := range g.Seats {
			if p != nil && !p.Eliminated && p.ID != t.ID {
				g.GrantCantAttackPlayerUntilTurnOfForEffect(t.ID, p.ID, you, "Know Evil — can't attack with creatures", ctx.Source())
			}
		}
	}
	if t, ok := ctx.ClauseTarget(1); ok && t.Kind == game.TargetPlayer {
		if err := (effects.RestrictCasting{
			Player:   t.ID,
			Rule:     game.CastBanRule{Kind: game.CastBanOutright, Filter: game.PermissionFilter{CreatureOnly: true}},
			Label:    "Know Evil — can't cast creature spells until your next turn",
			Duration: until,
		}).Apply(ctx); err != nil {
			return err
		}
	}
	if t, ok := ctx.ClauseTarget(2); ok && t.Kind == game.TargetPlayer {
		if err := (effects.RestrictCasting{
			Player:   t.ID,
			Rule:     game.CastBanRule{Kind: game.CastBanOutright, Filter: game.PermissionFilter{NoncreatureOnly: true}},
			Label:    "Know Evil — can't cast noncreature spells until your next turn",
			Duration: until,
		}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
