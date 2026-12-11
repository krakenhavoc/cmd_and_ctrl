package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Inspirit — Instant {2}{W} (Onslaught, S82 gap batch d046, #5610):
//
//	"Untap target creature. It gets +2/+4 until end of turn."
//
// The untap, then a layer 7c +2/+4 locked in as the spell resolves (CR 611.2c).
// A target that has become illegal is not affected at all (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "90fd82e8-f638-4ba4-a03c-a30d46f93a39",
		Name:         "Inspirit",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		Purpose:      effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 2, 4)), game.AnswerPump|game.AnswerCombatGrant),
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			id := effects.FirstLegalCardTarget(ctx)
			if id == (game.Card{}).InstanceID {
				return nil
			}
			if err := (effects.UntapTarget{Target: id}).Apply(ctx); err != nil {
				return err
			}
			return effects.BoostUntilEOT{Target: id, Power: 2, Toughness: 4, Label: "Inspirit — +2/+4"}.Apply(ctx)
		},
	})
}
