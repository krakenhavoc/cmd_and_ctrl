package cardsg

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Glyph of Delusion — Instant {U} (Legends, S82 OLD batch 874, #5639):
//
//	"Put X glyph counters on target creature that target Wall blocked this turn,
//	 where X is the power of that blocked creature. The creature gains "This
//	 creature doesn't untap during your untap step if it has a glyph counter on
//	 it" and "At the beginning of your upkeep, remove a glyph counter from this
//	 creature.""
//
// Mindbender Spores' bundle with glyph counters: two target clauses, the second
// related to the first by a block made this turn (BlockedThisTurnByTarget, judged
// as the spell is cast and again as it resolves). X is the blocked creature's power
// as the spell resolves, through the layers (CR 608.2c); the abilities are granted
// with no duration, for as long as it stays the same permanent (CR 611.2a).
func init() {
	const (
		kind  = "glyph"
		grant = "glyph-of-delusion/glyph"
	)
	effects.Register(effects.Spec{
		OracleID:     "e23ba169-4eb5-4083-a199-ac7e3026e67f",
		Name:         "Glyph of Delusion",
		Purpose:      game.Purpose{Answers: game.AnswerRestrict},
		Completeness: effects.CompletenessFull,
		Targets: effects.Clauses(
			effects.TargetCreature("target Wall", effects.OfSubtype("Wall")),
			effects.BlockedThisTurnByTarget(effects.TargetCreature("target creature that target Wall blocked this turn"), 0),
		),
		Grants: []effects.AbilityGrant{{
			Key: grant,
			UntapStepRestrictions: []game.UntapStepRestriction{{
				Label: "This creature doesn't untap during your untap step if it has a glyph counter on it.",
				Restricts: func(target *game.Card, _ *game.Game, source *game.Card) bool {
					return source != nil && target.InstanceID == source.InstanceID && target.Counters[kind] > 0
				},
			}},
			Triggered: []game.TriggeredAbility{
				effects.AtYourUpkeep("Glyph of Delusion — remove a glyph counter from this creature", effects.RemoveACounterFromThis(kind)),
			},
			Text: "This creature doesn't untap during your untap step if it has a glyph counter on it. At the beginning of your upkeep, remove a glyph counter from this creature.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			if _, ok := ctx.ClauseTarget(0); !ok {
				return nil
			}
			t, ok := ctx.ClauseTarget(1)
			if !ok || !effects.OnBattlefield(ctx.Game, t.ID) {
				return nil
			}
			c, ok := ctx.Game.LookupCardForEffect(t.ID)
			if !ok {
				return nil
			}
			if x := c.CurrentPower(); x > 0 {
				if err := (effects.AddCounter{Target: t.ID, Kind: kind, N: x}).Apply(ctx); err != nil {
					return err
				}
			}
			return effects.GrantAbilitiesFor{
				Target:   t.ID,
				Keys:     []string{grant},
				Duration: game.IndefiniteDuration(),
				Label:    "Glyph of Delusion — the creature gains the glyph abilities",
			}.Apply(ctx)
		},
	})
}
