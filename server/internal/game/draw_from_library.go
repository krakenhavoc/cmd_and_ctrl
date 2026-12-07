package game

import (
	"errors"

	"github.com/google/uuid"
)

// draw_from_library.go — seam S8-10 (#6479): "draw a card from an
// opponent's library" (Very Cryptic Command), "you may draw a card from
// that player's library" (Spy Eye), "each player draws a card from the
// library of the player to their right" (Centrifuge).
//
// It is a draw (CR 121.1), the drawer's: the event's DrawPlayer is the
// drawer, so every draw replacement ("if you would draw a card, …"), draw
// limit (CR 121.2b) and draw payoff sees an ordinary draw by them. The only
// difference is which card the draw takes: the top card of another
// player's library, recorded as data on the draw event
// (ReplacementEvent.DrawFrom) and carried through every pause and restore
// with the rest of the event, so no route from Game to a func is added. The
// card goes to the drawer's hand and stays its owner's card. A draw from
// an empty library is the drawer's attempted draw (CR 121.4).

// DrawFromLibraryThenForEffect makes `drawer` draw one card from `from`'s
// library and then runs `then` (a registered DrawThen, zero for none), which
// waits for any prompt the draw pauses on. An instruction-size replacement
// (Quantum Riddler's "that many plus one") adds draws from the same library.
// `from` uuid.Nil, or the drawer, is an ordinary draw.
//
// Caller must hold g.mu (write), which a resolution frame already does.
func (g *Game) DrawFromLibraryThenForEffect(drawer, from uuid.UUID, then DrawThen) error {
	if from == drawer {
		from = uuid.Nil
	}
	n := g.drawInstructionSizeLocked(drawer, 1)
	if n <= 0 {
		return g.runDrawThenLocked(then)
	}
	ev := &ReplacementEvent{
		Kind: RepEventDraw, Actor: drawer, DrawPlayer: drawer,
		DrawCount: 1, drawThen: then, DrawFrom: from,
		DrawCycled: g.resolvingCyclingCardLocked(drawer),
	}
	if n > 1 {
		ev.drawPending = []pendingDraw{{player: drawer, count: n - 1}}
	}
	_, err := g.drawEventLocked(ev)
	if errors.Is(err, ErrZoneEmpty) {
		return nil
	}
	return err
}
