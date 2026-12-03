package cardssh

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Shroomsday, Feast Spoiler — {3}{B}{G} Legendary Creature — Plant 4/5
// (Unknown Event, S82 gap7 f069, #6479):
//
//	"Shroomsday gets +X/+X, where X is the number of poison counters among
//	 players.
//	 At the beginning of each player's upkeep, they create a Food token with
//	 vanishing 2 and "When the last time counter is removed from this Food,
//	 you lose 3 life and get two poison counters." (They can still eat it
//	 before it goes bad.)"
//
// A layer 7c +X/+X read live, and an each-upkeep trigger whose token goes to
// the upkeep's player, with two time counters (vanishing 2) and its own
// last-counter trigger beside vanishing's sacrifice.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "dd78f4fe-d481-4533-9326-5a2593cfed64",
		Name:         "Shroomsday, Feast Spoiler",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Tokens: 1},
		Static:       []game.StaticAbility{effects.PumpSelfCreatureOrAttachedPer(1, 1, effects.ShroomsdayPoisonAmongPlayers)},
		Triggered: []game.TriggeredAbility{
			effects.AtEachUpkeep("Shroomsday, Feast Spoiler — that player creates a Food token with vanishing 2", effects.ShroomsdayUpkeepFood),
		},
	})
}
