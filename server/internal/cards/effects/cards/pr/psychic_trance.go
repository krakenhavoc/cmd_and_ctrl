package cardspr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Psychic Trance — Instant {2}{U}{U} (Onslaught, S82 gap batch d048, #5610):
//
//	"Until end of turn, Wizards you control gain "{T}: Counter target spell.""
//
// Flame Fusillade's grant (ADR 0093) over the Wizards you control as the spell
// resolves: the set is fixed then (CR 611.2c), read through the layered view, so a
// Wizard that arrives later this turn does not get the ability. A Wizard with
// summoning sickness still cannot pay {T} (CR 302.6).
//
// No simplification.
func init() {
	const grant = "psychic-trance/tap-counter"
	effects.Register(effects.Spec{
		OracleID:     "5870175d-83df-43af-b199-fcd1e60b824e",
		Name:         "Psychic Trance",
		Purpose:      game.Purpose{Answers: game.AnswerRemove},
		Completeness: effects.CompletenessFull,
		Grants: []effects.AbilityGrant{{
			Key: grant,
			Activated: []effects.ActivatedAbility{{
				Label:   "{T}: Counter target spell.",
				Purpose: effects.ForTargets(effects.CountersTarget(0)),
				Cost:    effects.TapCost(),
				Targets: effects.TargetSpell("target spell"),
				Effect:  effects.CounterTheChosenSpell,
			}},
			Text: "{T}: Counter target spell.",
		}},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.GrantAbilitiesFor{
				Match:    effects.And(effects.Creature(), effects.YouControl(), effects.Subtype("Wizard")),
				Keys:     []string{grant},
				Duration: effects.DurationUntilEndOfTurn(ctx),
				Label:    "Psychic Trance — Wizards you control can counter a spell until end of turn",
			}.Apply(ctx)
		},
	})
}
