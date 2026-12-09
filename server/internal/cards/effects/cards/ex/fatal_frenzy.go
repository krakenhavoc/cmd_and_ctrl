package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fatal Frenzy — Instant {2}{R} (Planar Chaos, #5595, S82 gap batch d082):
//
//	"Until end of turn, target creature you control gains trample and gets +X/+0,
//	 where X is its power. Sacrifice it at the beginning of the next end step."
//
// X is the creature's power as the spell resolves (Rush of Blood's +X/+0),
// locked in (CR 611.2c); the trample is a keyword grant until end of turn; the
// sacrifice is a delayed trigger naming the object it was (CR 400.7,
// Wings of Hubris), which its controller carries out only while the creature is
// still theirs.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "332ccaac-e3f2-4c49-824b-ebbef8a81447",
		Name:         "Fatal Frenzy",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature you control", effects.YouControl()),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "trample")), game.AnswerPump|game.AnswerCombatGrant),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			c, found := ctx.Game.LookupCardForEffect(id)
			if !found {
				return nil
			}
			if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Fatal Frenzy — trample until end of turn"}).Apply(ctx); err != nil {
				return err
			}
			if err := (effects.BoostUntilEOT{Target: id, Power: c.CurrentPower(), Label: "Fatal Frenzy — +X/+0"}).Apply(ctx); err != nil {
				return err
			}
			return effects.ScheduleDelayedTrigger{
				Label:  "Fatal Frenzy — sacrifice it",
				Body:   effects.Cmdr2S12SoulstokeSacrifice,
				Params: game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}},
			}.Apply(ctx)
		},
	})
}
