package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Spiritualize — Instant {2}{W} (Odyssey, #5613):
//
//	"Until end of turn, whenever target creature deals damage, you gain that much
//	 life.
//	 Draw a card."
//
// A repeating delayed triggered ability with a stated duration (CR 603.7b),
// controlled by the caster, fired by every damage the chosen creature deals this
// turn (combat or not, to a player or a creature): it gains the amount actually
// dealt. It follows the creature as the object it was when targeted (CR 400.7).
// The card is drawn as the spell resolves, whether or not the creature is still
// a legal target; with an illegal target the whole spell does nothing
// (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "15c4a13e-33ae-4d08-bb1a-535d8b82ca07",
		Name:         "Spiritualize",
		Purpose:      game.Purpose{Draws: 1, Answers: game.AnswerValue},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			t, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			ref, ok := ctx.Game.PermanentRefForEffect(t)
			if !ok {
				return nil
			}
			if err := (effects.DelayedOnEvent{
				Label:      "Spiritualize — you gain that much life",
				On:         []game.EventKind{game.EventDealDamage},
				Condition:  effects.OldD022SpiritualizeCondition,
				CondParams: game.EffectParams{Object: ref},
				Body:       effects.OldD022SpiritualizeGain,
				Repeats:    true,
			}).Apply(ctx); err != nil {
				return err
			}
			return effects.DrawCards{Player: item.Controller, N: 1}.Apply(ctx)
		},
	})
}
