package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Snarling Undorak — Creature — Beast {2}{G}{G}, 3/3 (Onslaught, S82, #5610):
//
//	"{2}{G}: Target Beast creature gets +1/+1 until end of turn.
//	 Morph {1}{G}{G}"
//
// A mana-only row aimed at any Beast creature, itself included, read through
// the layered subtypes (a changeling is a Beast). The face-down cast and the
// turn-up are the keyword's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "a932e265-604a-4aed-b8a9-6234a3db16a5",
		Name:             "Snarling Undorak",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{G}{G}")},
		Activated: []effects.ActivatedAbility{{
			Label: "{2}{G}: Target Beast creature gets +1/+1 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerProtect, Targets: game.ForTargets(game.TargetPurpose{
				Slot: 0, UntilEndOfTurn: game.TargetBenefit, Pump: &game.Pump{Power: 1, Toughness: 1},
			})},
			Cost:    effects.ManaCost("{2}{G}"),
			Targets: effects.TargetCreature("target Beast creature", effects.HasSubtype("Beast")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind == game.TargetCard {
						return effects.BoostUntilEOT{Target: t.ID, Power: 1, Toughness: 1, Label: "Snarling Undorak — +1/+1"}.Apply(ctx)
					}
				}
				return nil
			},
		}},
	})
}
