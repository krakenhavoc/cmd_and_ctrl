package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_10_helpers.go — seam S8-10 (#6479): drawing a card from
// another player's library. The engine half is game/draw_from_library.go
// (ReplacementEvent.DrawFrom): the draw is the drawer's, so every draw
// replacement, limit and payoff sees an ordinary draw, and only the card it
// takes is the top card of the other library.

// DrawACardFromLibrary is "<drawer> draws a card from <from>'s library",
// then `then` (a registered game.DrawThen; zero for none), which waits for
// any prompt the draw pauses on. A drawer no longer in the game draws
// nothing.
func DrawACardFromLibrary(ctx *Context, drawer, from uuid.UUID, then game.DrawThen) error {
	if p := ctx.Game.PlayerByIDForEffect(drawer); p == nil || p.Eliminated {
		return nil
	}
	return ctx.Game.DrawFromLibraryThenForEffect(drawer, from, then)
}

// DrawFromTheRightStep is one step of "each player draws a card from the
// library of the player to their right" (Centrifuge): the draw of the first
// player at or after position i of the walk (each player still in the game,
// the active player first and then in turn order, CR 121.2c) who has someone
// to their right (game.AttackDirectionRight), from that player's library.
// The draw's continuation is `step` with N set to the next position, so the
// next player's draw waits for this one; the card's step calls back here
// with d.N, d.Player and d.Source. done is true when no player is left to
// draw, and the caller then does what the card says comes after.
func DrawFromTheRightStep(g *game.Game, i int, step game.DrawThenRef, you, source uuid.UUID) (done bool, err error) {
	players := ApnapPlayers(g)
	for ; i < len(players); i++ {
		p := g.PlayerByIDForEffect(players[i])
		if p == nil || p.Eliminated {
			continue
		}
		right := g.NearestOpponentForEffect(p.ID, game.AttackDirectionRight)
		if right == uuid.Nil {
			continue
		}
		return false, g.DrawFromLibraryThenForEffect(p.ID, right, game.DrawThen{Ref: step, Player: you, Source: source, N: i + 1})
	}
	return true, nil
}
