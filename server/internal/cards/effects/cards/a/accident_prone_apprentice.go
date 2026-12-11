package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Accident-Prone Apprentice // Amphibian Accident — an Adventure card
// (CR 715, Alchemy: Wilds of Eldraine, S82 GAP7 f132, #6479):
//
//	Accident-Prone Apprentice — Creature — Otter Wizard {1}{R}, 1/1
//	  "Whenever you cast a noncreature spell, Accident-Prone Apprentice
//	   perpetually gets +1/+1. This ability also triggers if this card is in
//	   exile."
//	Amphibian Accident — Instant — Adventure {1}{U}
//	  "Until end of turn, target creature loses all abilities and becomes a
//	   blue Frog with base power and toughness 1/1."
//
// The creature's trigger is the card's own perpetual change (S7-04), made
// from the battlefield and from exile (CR 113.6; the owner is "you" there,
// CR 108.4), so it keeps growing while it waits on its Adventure. The
// Adventure half is Turn to Frog's body, registered under the "#1" key.
//
// No simplification.
func init() {
	const oracle = "71724015-e313-46a0-a8bc-d4ad9b86c126"
	effects.Register(effects.Spec{
		OracleID:     oracle,
		Name:         "Accident-Prone Apprentice",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Gap7PerpetualSelfWhere(game.EventCast, effects.B10NoncreatureSpellCastByYou,
				"Accident-Prone Apprentice — this creature perpetually gets +1/+1",
				[]game.Mod{game.ModifyPTMod(1, 1)}, game.ZoneExile),
		},
	})
	effects.Register(effects.Spec{
		OracleID:     oracle + "#1",
		Name:         "Amphibian Accident",
		Purpose:      game.Purpose{Answers: game.AnswerRemove | game.AnswerRestrict},
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetCreature("target creature"),
		OnResolve:    effects.Gap7TurnTargetIntoFrog("Amphibian Accident — loses all abilities and becomes a blue Frog with base power and toughness 1/1"),
	})
}
