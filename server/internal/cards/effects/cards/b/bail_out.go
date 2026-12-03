package cardsb

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Bail Out — Instant {B} (Alchemy: Aetherdrift, S82 GAP7 f093, #6479):
//
//	"Until end of turn, target creature you control gains "When this
//	 creature dies, return it to the battlefield tapped under its owner's
//	 control. It deals 1 damage to each opponent."
//	 Overload {2}{B}{B}"
//
// Verdant Rebirth's duration grant of a death trigger (ADR 0093). Cast for
// its overload cost the spell names no target and every creature you
// control as it resolves gains the ability (CR 702.96b, 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "37e4b9fe-e90a-4c65-8ad7-8db603230a89",
		Name:         "Bail Out",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerProtect},
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		AlternativeCosts: []game.AlternativeCost{
			effects.CostWithPurpose(effects.Overload("{2}{B}{B}"), game.Purpose{Answers: game.AnswerProtect}),
		},
		Grants: []effects.AbilityGrant{{
			Key: bailOutGrant,
			Triggered: []game.TriggeredAbility{
				effects.WhenThisDies("Bail Out — return it to the battlefield tapped under its owner's control; it deals 1 damage to each opponent", effects.OldF093ReturnTappedAndPing),
			},
			Text: "When this creature dies, return it to the battlefield tapped under its owner's control. It deals 1 damage to each opponent.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, match, ok := effects.OldB424Subject(ctx, effects.YouControl())
			if !ok {
				return nil
			}
			return effects.GrantAbilitiesFor{
				Target: id,
				Match:  match,
				Keys:   []string{bailOutGrant},
				Label:  "Bail Out — gains \"When this creature dies, return it to the battlefield tapped\" until end of turn",
			}.Apply(ctx)
		},
	})
}

// bailOutGrant is the granted bundle's key. An on-disk identity: never
// renamed, never reused.
const bailOutGrant = "bail-out/dies-return-tapped-ping"
