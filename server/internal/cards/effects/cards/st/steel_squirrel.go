package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Steel Squirrel — Artifact Creature — Squirrel {2}, 1/1 (Unfinity, S82 gap7
// f028):
//
//	"Whenever you roll a 5 or higher on a die, this creature gets +X/+X until
//	 end of turn, where X is the result.
//	 {6}: Roll a six-sided die."
//
// One trigger per die; X is that die's result, read off the event that
// triggered it (the natural result plus the roll's modifier, CR 706.2), so
// two dice of 5 or higher give two separate pumps. Its own {6} roll counts.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "91207a94-640b-4e3e-a459-6d097e66418d",
		Name:         "Steel Squirrel",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventRollDie, effects.RolledAtLeastOnADie(5),
				"Steel Squirrel — it gets +X/+X until end of turn, where X is the result",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					if !effects.OnBattlefield(g, item.SourceCardID) || ctx.IsNewSourceObject(item.SourceCardID) {
						return nil
					}
					x := item.Trigger.Event.RollResult()
					return effects.BoostUntilEOT{Target: item.SourceCardID, Power: x, Toughness: x, Label: "Steel Squirrel — +X/+X until end of turn"}.Apply(ctx)
				}),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "{6}: Roll a six-sided die.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{6}"),
			Effect:  effects.Do(effects.RollDice{Sides: 6, N: 1}),
		}},
	})
}
