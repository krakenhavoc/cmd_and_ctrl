package cardsbl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Blast from the Past — Instant {2}{R} (Unsanctioned, gap7 f048, #6479):
//
//	"Madness {R}, cycling {1}{R}, kicker {2}{R}, flashback {3}{R}, buyback
//	 {4}{R}
//	 Blast from the Past deals 2 damage to any target. If this spell was
//	 kicked, create a 1/1 red Goblin creature token."
//
// Five keywords on the engine's own seams: madness is the Spec field, cycling
// an activated ability from the hand (Ichor Slick's), kicker and buyback
// optional additional costs (CR 702.33, 702.27) and flashback an alternative
// cost from the graveyard (CR 702.34). They combine as printed: a flashbacked
// copy may also be kicked and bought back (a bought-back spell returns to hand
// rather than being exiled by flashback, CR 702.34a's replacement is the
// engine's). The damage goes first; the token is made if the spell was
// kicked, even when its target has become illegal for the damage.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:      "08638828-ce88-44d4-a6b2-1effb68ccbdf",
		Name:          "Blast from the Past",
		Completeness:  effects.CompletenessFull,
		Targets:       effects.TargetAny(),
		Purpose:       effects.WithAnswers(effects.ForTargets(effects.DamageToTarget(0, 2)), game.AnswerRemove|game.AnswerMakesBlocker),
		Madness:       "{R}",
		Activated:     []effects.ActivatedAbility{effects.Cycling("{1}{R}")},
		OptionalCosts: []game.AdditionalCost{effects.Kicker("{2}{R}"), effects.Buyback("{4}{R}")},
		CastableZones: []game.ZoneKind{game.ZoneGraveyard},
		AlternativeCosts: []game.AlternativeCost{
			effects.Flashback("{3}{R}"),
		},
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			if err := effects.DamageToFirstTargetStep(2)(item, ctx); err != nil {
				return err
			}
			if ctx.WasKicked() {
				return effects.CreateToken{Template: effects.TokenCard("1/1 red Goblin"), N: 1}.Apply(ctx)
			}
			return nil
		},
	})
}
