package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Skull Prophet — Creature — Human Druid {B}{G}, 3/1 (EDHREC rank
// 1389):
//
//	"{T}: Add {B} or {G}.
//	 {T}: Mill two cards. (Put the top two cards of your library into
//	 your graveyard.)"
//
// A two-colour mana dork that is also a self-mill engine. The mana
// is a pipe ability over the two printed colours, never narrowed to
// the commander's identity (the text names the colours, not the
// command zone); the mill is a CR 602 activated ability with a
// tap cost, so it uses the stack and can be responded to. Both taps
// are on a creature, so summoning sickness applies to each (CR
// 302.6) — the engine enforces that for mana abilities and activated
// abilities alike.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "39b51f62-8421-42d1-86d3-74fd6e6f31a2",
		Name:         "Skull Prophet",
		Completeness: effects.CompletenessFull,
		ManaAbilities: []effects.ManaAbility{{
			Cost:     effects.ManaAbilityCost{Tap: true},
			Produced: "{B|G}",
			Label:    "Add {B} or {G}",
		}},
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Mill two cards.",
			Purpose: game.Purpose{Answers: game.AnswerValue, SelfMills: 2},
			Cost:    effects.TapCost(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.MillCards{Player: item.Controller, N: 2}.Apply(effects.NewContext(g, item))
			},
		}},
	})
}
