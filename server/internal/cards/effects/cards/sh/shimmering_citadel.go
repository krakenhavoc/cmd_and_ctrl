package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Shimmering Citadel — Land (NAU, S82 gap batch e002, #6479):
//
//	"This land enters tapped.
//	 {T}: Add {W} or {U}.
//	 Exhaust — {3}{W}{U}, {T}: You draw two cards and gain 1 life. Put a
//	 depletion counter on this land. (Activate each exhaust ability only
//	 once.)"
//
// A tapped dual land with an exhaust activation (Riverchurn Monument's
// keyword bit). The depletion counter is part of the resolving effect.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e6a4df4b-9670-4b20-b7df-120ded6206e3",
		Name:         "Shimmering Citadel",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.SelfEntersTapped()},
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{W|U}",
			Label:    "Add {W} or {U}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "Exhaust — {3}{W}{U}, {T}: You draw two cards and gain 1 life. Put a depletion counter on this land.",
			Exhaust: true,
			Purpose: game.Purpose{Draws: 2, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{3}{W}{U}"), effects.TapCost()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := (effects.DrawCards{N: 2}).Apply(ctx); err != nil {
					return err
				}
				if err := (effects.GainLife{Amount: 1}).Apply(ctx); err != nil {
					return err
				}
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				return effects.AddCounter{Target: item.SourceCardID, Kind: "depletion", N: 1}.Apply(ctx)
			},
		}},
	})
}
