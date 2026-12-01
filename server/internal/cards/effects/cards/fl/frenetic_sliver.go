package cardsfl

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const freneticSliverGrant = "frenetic-sliver/flip"

// Frenetic Sliver — Creature — Sliver {1}{U}{R}, 2/2 (Secret Lair Drop):
//
//	"All Slivers have "{0}: If this permanent is on the battlefield, flip a coin. If
//	 you win the flip, exile this permanent and return it to the battlefield under
//	 its owner's control at the beginning of the next end step. If you lose the flip,
//	 sacrifice it.""
//
// A granted {0} ability on every Sliver (ADR 0093), activated by the Sliver's
// controller. As it resolves the Sliver is checked first (CR 608.2b): one that has
// left, or came back as a new object, does nothing, no coin is flipped. The flip is
// called by the controller (keyed, #4253): a won flip exiles the Sliver and
// schedules its return at the beginning of the next end step under its owner's
// control (Flicker's delayed return, CR 603.7), untapped; a lost flip sacrifices it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b1af4207-e546-4bde-950b-3234dfffe278",
		Name:         "Frenetic Sliver",
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: freneticSliverGrant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{0}: If this permanent is on the battlefield, flip a coin. If you win the flip, exile this permanent and return it to the battlefield under its owner's control at the beginning of the next end step. If you lose the flip, sacrifice it.",
				Purpose: game.Purpose{Answers: game.AnswerValue},
				Cost:    effects.ManaCost("{0}"),
				Effect:  effects.OldC002FreneticFlip,
			}},
			Text: "{0}: If this permanent is on the battlefield, flip a coin. If you win the flip, exile this permanent and return it to the battlefield under its owner's control at the beginning of the next end step. If you lose the flip, sacrifice it.",
		}},
		Static: []game.StaticAbility{
			effects.TribalAbilityGrant(effects.TribeFilter{Tribes: []string{"Sliver"}}, freneticSliverGrant),
		},
	})
}
