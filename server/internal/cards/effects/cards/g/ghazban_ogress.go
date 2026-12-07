package cardsg

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ghazbán Ogress — Creature — Ogre {G}, 2/2 (Unglued, S82
// GAP8 seam S8-33, #6479):
//
//	"When this creature enters, if one player has won more Magic games that
//	 day than any other player, that player gains control of this creature."
//
// The owner's answer to Q14 (a) reads C2's own game history: as the table
// starts, the lobby stamps each signed-in seat with the games its person
// has won today (UTC), and this table's own finished match games are
// folded in by the day they ended (game.GamesWonOnLocked). "That day" is
// the server's UTC day (Q11 (a)). The players compared are the players
// still in this game; a guest, a bot and a table with no database have no
// history and count only this table's games. An intervening "if" (CR
// 603.4): checked as it enters and again as it resolves, where the player
// is read again. A tie for the most names nobody. When that player already
// controls it nothing changes; the control lasts until it leaves or another
// effect changes it (CR 611.2a).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6eb03f6c-9293-4403-8bd1-5e32629fc791",
		Name:         "Ghazbán Ogress",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.InterveningIfYou("one player has won more Magic games that day than any other player",
				func(g *game.Game, _ uuid.UUID) bool { return effects.MostGamesWonToday(g) != uuid.Nil },
				effects.WhenThisEnters("Ghazbán Ogress — the player who has won the most Magic games today gains control of this creature",
					effects.Do(effects.Instruction(func(ctx *effects.Context) error {
						most := effects.MostGamesWonToday(ctx.Game)
						if most == uuid.Nil || most == ctx.Controller() || !effects.OnBattlefield(ctx.Game, ctx.Source()) {
							return nil
						}
						return effects.GainControl{
							Target:     ctx.Source(),
							Controller: most,
							Duration:   game.IndefiniteDuration(),
							Label:      "Ghazbán Ogress — the player who has won the most Magic games today gains control of it",
						}.Apply(ctx)
					})))),
		},
	})
}
