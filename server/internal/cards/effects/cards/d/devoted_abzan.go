package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Devoted Abzan — Creature — Dog Cleric {B}, 1/1 (Unknown Event, S82 gap7
// f055, #6479):
//
//	"{5}, {T}: You draw a card and lose 1 life. This ability costs X less to
//	 activate, where X is your devotion to Abzan. (Each {W}, {B}, or {G} in
//	 the mana costs of permanents you control counts towards your devotion to
//	 Abzan.)"
//
// Battlefield Butcher's ability cost modifier (CR 602.2b, 601.2f): only the
// generic {5} is reduced, and the {T} is still paid. Devotion counts the mana
// costs of permanents (CR 700.5), Devoted Abzan's own {B} included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0e95ea87-6273-470c-9ddb-0926a4e205c0",
		Name:         "Devoted Abzan",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{5}, {T}: You draw a card and lose 1 life. This ability costs X less to activate, where X is your devotion to Abzan.",
			Purpose: game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Cost:    effects.Plus(effects.ManaCost("{5}"), effects.TapCost()),
			CostModifiers: []game.CostModifier{
				effects.CostsLessEach(func(q game.CostQuery) int { return devotionOf(q, effects.DevotionToAbzan) },
					"This ability costs X less to activate, where X is your devotion to Abzan."),
			},
			Effect: effects.Do(effects.DrawCards{N: 1}, effects.GainLife{Amount: -1}),
		}},
	})
}

// devotionOf is a cost query's controller's devotion by `count`.
func devotionOf(q game.CostQuery, count func(*game.Game, uuid.UUID) int) int {
	if q.Game == nil {
		return 0
	}
	return count(q.Game, q.Controller)
}
