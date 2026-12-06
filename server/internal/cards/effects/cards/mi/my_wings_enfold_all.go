package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// My Wings Enfold All — Scheme (Duskmourn Commander, GAP7 batch f216, seam
// S7-19, #6479):
//
//	"When you set this scheme in motion, choose one —
//	 • Draw two cards.
//	 • Until end of turn, whenever you cast an instant or sorcery spell,
//	   copy it. You may choose new targets for the copy."
//
// A modal triggered ability (CR 700.2, 603.3c). The second mode is The
// Mirari Conjecture's chapter III: a repeating delayed trigger (CR 603.7b)
// over every instant or sorcery spell you cast until the turn ends; the
// copy is created, not cast, so it does not trigger it again.
//
// No simplification.
func init() {
	const name = "My Wings Enfold All"
	effects.Register(effects.Spec{
		OracleID:     "70e88a40-a0fb-45e9-980e-70aad1fbf309",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.F215WithModes(effects.WhenYouSetThisSchemeInMotion(name+" — choose one",
				func(*game.Game, *game.StackItem) error { return nil }),
				effects.ChooseOne(
					effects.ModeWithPurpose(effects.ModeDoing("Draw two cards.", nil,
						func(_ *game.StackItem, ctx *effects.Context, _ int) error {
							return effects.DrawCards{N: 2}.Apply(ctx)
						}), game.Purpose{Draws: 2}),
					effects.ModeDoing("Until end of turn, whenever you cast an instant or sorcery spell, copy it. You may choose new targets for the copy.", nil,
						func(_ *game.StackItem, ctx *effects.Context, _ int) error {
							return effects.DelayedOnEvent{
								Label:      name + " — copy that spell; you may choose new targets",
								On:         []game.EventKind{game.EventCast},
								Condition:  effects.YouNextCastCondition,
								CondParams: game.EffectParams{Filter: game.CastFilter{Types: []string{"Instant", "Sorcery"}}},
								Body:       effects.CopyTheSpellBody,
								Repeats:    true,
							}.Apply(ctx)
						}),
				)),
		},
	})
}
