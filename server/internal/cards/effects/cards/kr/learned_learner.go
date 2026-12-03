package cardskr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Learned Learner — Creature — Cephalid Wizard {U}, 0/3 (Mystery Booster 2
// playtest, S82 gap7 f040, #6479):
//
//	"As long as you have a maximum hand size other than 7, Learned Learner has
//	 "{T}: Draw a card.""
//
// The creature's {T}: Draw a card ability, usable only while its controller's
// effective maximum hand size (folded in timestamp order, ADR 0113 §3,
// Game.EffectiveMaxHandSizeLocked) is anything but seven; "no maximum hand size"
// is not seven either. The condition is read live at each activation, so it is
// exact the moment a hand-size change resolves (a hand-size change does not
// restart the layer pass, which a granted ability would wait for). The ability
// is the creature's own, so summoning sickness applies to the {T} cost.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9af031ca-2aef-4c11-982d-83c463615bf1",
		Name:         "Learned Learner",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{T}: Draw a card.",
			Cost:    effects.TapCost(),
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Condition: func(g *game.Game, controller, _ uuid.UUID) bool {
				return g.EffectiveMaxHandSizeLocked(g.PlayerByIDForEffect(controller)) != game.DefaultMaxHandSize
			},
			Effect: effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}
