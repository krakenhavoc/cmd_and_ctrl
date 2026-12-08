package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// It Came from Planet Glurg — Legendary Creature — Alien Ooze {X}{X}{G}{U},
// 0/0 (Unfinity, S8-18, #6479):
//
//	"You may have It Came from Planet Glurg enter as a copy of X different
//	 creatures on the battlefield. (It has their total power, total
//	 toughness, combined mana costs, all text boxes, names, art, and so
//	 on.)"
//
// Clone's entry copy (CR 614.1c, 707.2), asked X times among the creatures
// not yet chosen, with the chosen creatures' copiable values combined
// (game/combined.go): their total power and toughness, every mana cost,
// type, text box and name. It is not targeting, so hexproof does not stop
// a pick. Declining, X of 0, or fewer than X creatures to choose from and
// it enters as itself, a 0/0 that dies (CR 704.5f).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d9aecc0c-1383-431e-b235-67039ac2d5b3",
		Name:         "It Came from Planet Glurg",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.EntersAsCopyOfXDifferentCreatures("It Came from Planet Glurg")},
	})
}
