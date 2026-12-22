package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Angus Mackenzie — Legendary Creature — Human Cleric {G}{W}{U}, 2/2
// (Legends, S82 OLD b866, #5639):
//
//	"{G}{W}{U}, {T}: Prevent all combat damage that would be dealt this turn.
//	 Activate only before the combat damage step."
//
// Fog's shield (PreventAllCombatDamageThisTurn, CR 615.1) behind a timing
// condition (CR 602.5b): any turn, from its beginning through the declare
// blockers step (Blood Frenzy's OldB755BeforeTheCombatDamageStep). The view and the legal
// enumerator read the same closure, so the ability greys out once combat
// damage begins. A tap ability, so summoning sickness applies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d5e6ac6b-5786-4d98-8037-0867e365fc93",
		Name:         "Angus Mackenzie",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{G}{W}{U}, {T}: Prevent all combat damage that would be dealt this turn. Activate only before the combat damage step.",
			Purpose: game.Purpose{Answers: game.AnswerPrevent, PreventsCombatDamageOnly: true},
			Cost:    effects.Plus(effects.ManaCost("{G}{W}{U}"), effects.TapCost()),
			Condition: func(g *game.Game, controller, source uuid.UUID) bool {
				return effects.OldB755BeforeTheCombatDamageStep(g, controller, game.Card{})
			},
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.PreventAllCombatDamageThisTurn{Label: "Angus Mackenzie: prevent combat damage"}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
