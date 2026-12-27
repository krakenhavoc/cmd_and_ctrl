package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Gus — Creature — Gus {2}{G}, 0/0 (Unglued, S7-30, #6479):
//
//	"This creature enters with a +1/+1 counter on it for each Magic game
//	 you have lost to one of your opponents since you last won a game
//	 against them."
//
// The owner's answer to Q14 (a) reads C2's own game history: the lobby
// stamps each signed-in seat with the games it lost to each opponent
// since it last won against them (game.SetPriorGames), and
// GamesLostToSinceLastWinLocked folds in this table's own finished
// games. Each opponent's tally is a separate count, so the counters are
// their sum. A guest, a bot and a table with no database read zero, so
// Gus is a 0/0 that dies. A CR 614.1c self-replacement on the entry.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e5629564-fc52-4723-bf65-262f30354288",
		Name:         "Gus",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{gusEntry()},
	})
}

// gusEntry is "this creature enters with a +1/+1 counter on it for each
// Magic game you have lost to one of your opponents since you last won
// a game against them", counted as it enters.
func gusEntry() game.ReplacementEffect {
	return game.ReplacementEffect{
		RowLabel:  "Enters with a +1/+1 counter on it for each Magic game you have lost to one of your opponents since you last won a game against them.",
		EntryOnly: true,
		Watches:   []game.EventKind{game.EventZoneMove},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			return ev.Kind == game.RepEventMove &&
				ev.NewZone == game.ZoneBattlefield &&
				src != nil && ev.CardID == src.InstanceID &&
				gusGamesLost(g, src) > 0
		},
		Replace: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) error {
			ev.AddCounterAtETB(game.CounterPlusOne, gusGamesLost(g, src))
			return nil
		},
	}
}

// gusGamesLost is the sum, over the entering permanent's controller's
// opponents, of the games they have lost to that opponent since they
// last won a game against them.
func gusGamesLost(g *game.Game, src *game.Card) int {
	you := src.Controller
	n := 0
	for _, p := range g.Seats {
		if g.IsOpponent(you, p.ID) {
			n += g.GamesLostToSinceLastWinLocked(you, p.ID)
		}
	}
	return n
}
