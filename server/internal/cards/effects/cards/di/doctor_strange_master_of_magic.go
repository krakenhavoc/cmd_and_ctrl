package cardsdi

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Doctor Strange, Master of Magic — Legendary Creature — Human Sorcerer
// Hero {2}{W}{U}, 2/3 (Secret Lair Countdown, #5463):
//
//	"Flying, vigilance, prowess
//	 {T}: Draw a card. Activate only if you've cast a noncreature spell
//	 this turn."
//
// The keywords are printed (prowess is the engine's keyword trigger).
// The draw is gated on the per-turn cast tally's noncreature count, taken
// as each spell became cast, so a noncreature spell that was since
// countered still counts. The {T} is the symbol, so summoning sickness
// applies.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "554ac5df-b49c-4041-963d-408160f59fc1",
		Name:            "Doctor Strange, Master of Magic",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying", "vigilance", "prowess"},
		Activated: []effects.ActivatedAbility{{
			Label:     "{T}: Draw a card. Activate only if you've cast a noncreature spell this turn.",
			Cost:      effects.TapCost(),
			Condition: castANoncreatureSpellThisTurn,
			Purpose:   game.Purpose{Draws: 1, Answers: game.AnswerValue},
			Effect:    effects.Do(effects.DrawCards{N: 1}),
		}},
	})
}

// castANoncreatureSpellThisTurn is "activate only if you've cast a
// noncreature spell this turn".
func castANoncreatureSpellThisTurn(g *game.Game, controller, _ uuid.UUID) bool {
	return g.CastTallyFor(controller).Noncreature > 0
}
