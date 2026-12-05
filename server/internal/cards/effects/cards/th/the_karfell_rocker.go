package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Karfell Rocker — Legendary Creature — Human Bard {2}{U}, 2/3 (Unknown Event,
// S82 gap7 f166, #6479):
//
//	"Whenever you cast a LOUD spell, draw a card. (A LOUD spell has mana value 5
//	 or greater or has three or more words in its name.)"
//
// The spell's mana value is read as it is cast, with X as chosen (CR 202.3e); a
// word is a run of characters between spaces, so "Hurly-Burly Hero Now" is three.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e402664d-b9ae-4b18-a4a0-b7e8033dd9b3",
		Name:         "The Karfell Rocker",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(effects.LoudSpell(), "The Karfell Rocker — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
}
