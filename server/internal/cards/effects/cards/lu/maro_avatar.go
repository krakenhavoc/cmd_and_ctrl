package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Maro Avatar — Vanguard (MTGO Vanguard, hand +2, life -7):
//
//	"Tap an untapped creature you control, Discard a card: Target
//	 creature you control gets +X/+X until end of turn, where X is the
//	 number of cards in your hand."
//
// An activated ability of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). Both halves of the cost are paid as it is announced, so
// X counts the hand after the discard, and it is counted as the ability
// resolves (CR 608.2h). The creature tapped is not the {T} symbol (CR
// 302.6): a creature that arrived this turn may pay it. No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "116ef292-7d5e-4b67-b8a2-fcec92d3d4e3",
		Name:         "Maro Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap an untapped creature you control, Discard a card: Target creature you control gets +X/+X until end of turn, where X is the number of cards in your hand.",
			Zones:   effects.VanguardZone,
			Purpose: effects.WithAnswers(effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0)), game.AnswerPump),
			Cost:    effects.Plus(effects.TapAnUntapped("an untapped creature you control", effects.Creature(), effects.YouControl()), effects.DiscardACard()),
			Targets: effects.TargetCreature("target creature you control", effects.YouControl()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				x := 0
				if p := g.PlayerByIDForEffect(item.Controller); p != nil && p.Hand != nil {
					x = p.Hand.Size()
				}
				return effects.BoostUntilEOT{Target: id, Power: x, Toughness: x, Label: "Maro Avatar — +X/+X"}.Apply(ctx)
			},
		}},
	})
}
