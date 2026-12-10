package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jaya Ballard Avatar — Vanguard (MTGO Vanguard, hand +0, life +1):
//
//	"{X}: Jaya Ballard Avatar deals an amount of damage chosen at random
//	 from 0 to X to any target. Activate only once each turn."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). The amount is an integer from 0 through X inclusive on
// the keyed pick stream, so an undo or a restore replays it. No
// simplification.
func init() {
	const label = "{X}: Jaya Ballard Avatar deals an amount of damage chosen at random from 0 to X to any target. Activate only once each turn."
	effects.Register(effects.Spec{
		OracleID:     "cda2022b-900e-4273-8aed-0951ec2155fb",
		Name:         "Jaya Ballard Avatar",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Zones:     effects.VanguardZone,
			Cost:      effects.ManaCost("{X}"),
			Condition: effects.OncePerTurnActivation(label),
			Targets:   effects.TargetAny(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				t, ok := effects.FirstLegalTarget(ctx)
				if !ok {
					return nil
				}
				n := g.ChooseIndexAtRandomForEffect(effects.RandomDraw(ctx), ctx.X()+1)
				if n <= 0 {
					return nil
				}
				return effects.DealDamage{Source: item.SourceCardID, Target: t.ID, Amount: n}.Apply(ctx)
			},
		}},
	})
}
