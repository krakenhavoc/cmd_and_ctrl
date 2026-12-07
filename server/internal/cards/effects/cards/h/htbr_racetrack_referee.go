package cardsh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Htbr, Racetrack Referee — Legendary Creature — Homunculus {1}{W}, 2/2
// (Unknown Event; S8-27, #6479):
//
//	"Players can't cast spells by paying alternative costs or without paying
//	 their mana costs. (Additional costs are still okay. Anything that
//	 replaces the mana cost like flashback or madness is not.)"
//
// A cast restriction on every player (CR 101.2: can't beats may), asked at
// announce through the one cast gate the engine, the move enumerator and
// the view share. It refuses a cast that claims an alternative cost or is
// cast through a permission that prices it or names an alternative-cost key
// (game.CastQuery.PaysInsteadOfManaCost, S8-27): flashback, escape, evoke,
// a face-down cast, cascade and every "without paying its mana cost".
// Retrace pays the mana cost plus a discard, so it is allowed; so are
// kicker and every other additional cost. A free cast offered during a
// resolution is then not a legal cast, and a "cast it if able" is declined.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "f1585bd1-5871-4dea-9bdd-587dbccd5931",
		Name:         "Htbr, Racetrack Referee",
		Completeness: effects.CompletenessFull,
		CastRestrictions: []game.CastRestriction{{
			Label:   "Players can't cast spells by paying alternative costs or without paying their mana costs.",
			Forbids: func(q game.CastQuery) bool { return q.PaysInsteadOfManaCost() },
		}},
	})
}
