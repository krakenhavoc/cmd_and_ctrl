package cardsmi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Mischievous Quanar — Creature — Beast {4}{U}, 3/3 (Scourge, S82 older-set gap
// d028, #5608):
//
//	"{3}{U}{U}: Turn this creature face down.
//	 Morph {1}{U}{U} (You may cast this card face down as a 2/2 creature for
//	 {3}. Turn it face up any time for its morph cost.)
//	 When this creature is turned face up, copy target instant or sorcery spell.
//	 You may choose new targets for that copy."
//
// Obscuring Aether's turn-face-down on itself (CR 708.2a), morph, and Dualcaster
// Mage's copy of a target instant or sorcery spell as a turned-face-up trigger.
//
// No simplification.
func init() {
	const label = "Mischievous Quanar — copy target instant or sorcery spell; you may choose new targets for the copy"
	effects.Register(effects.Spec{
		OracleID:         "30e3e48c-98dc-4d27-b7ea-e81d39f7d24e",
		Name:             "Mischievous Quanar",
		Completeness:     effects.CompletenessFull,
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{1}{U}{U}")},
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}{U}{U}: Turn this creature face down.",
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{3}{U}{U}"),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.TurnFaceDown{Source: item.SourceCardID, Targets: []uuid.UUID{item.SourceCardID}}.Apply(effects.NewContext(g, item))
			},
		}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisIsTurnedFaceUp(label, effects.CopyTargetedSpellWithNewTargets),
				effects.TargetInstantOrSorcerySpell("target instant or sorcery spell")),
		},
	})
}
