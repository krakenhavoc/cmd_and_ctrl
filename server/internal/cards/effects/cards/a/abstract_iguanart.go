package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Abstract Iguanart — Creature — Art Lizard {1}{R}, 1/1 (Unglued 2,
// #6479 f157):
//
//	"Whenever you cast a spell, note the first letter of its artist's name.
//	 If that letter wasn't already noted, put a +1/+1 counter on this
//	 creature."
//
// The artist is a fact of the spell card's printing (game.PrintedFacts.Artist).
// The letters are the creature's own notes, per object (Card.Notes, compared
// without regard to case), so a new Iguanart starts with none. A spell with
// no printing, or no artist, notes nothing.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "87a4806e-8d5e-473b-8d6d-665e45a5e042",
		Name:         "Abstract Iguanart",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WheneverYouCast(nil, "Abstract Iguanart — note the first letter of its artist's name; if it wasn't already noted, put a +1/+1 counter on this creature",
				effects.F157NoteArtistLetterOfSpell),
		},
	})
}
