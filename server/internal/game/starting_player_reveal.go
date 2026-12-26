package game

import (
	"fmt"

	"github.com/google/uuid"
)

// starting_player_reveal.go — S82 seam S10-20 (#6479), Impatient Iguana:
//
//	"If Impatient Iguana is in your opening hand and you're not the starting
//	 player, you may reveal it. If you do, you become the starting player."
//
// A CR 103.6 action (OpeningHandAction.BecomeStartingPlayer). CR 103.6: "Once
// the mulligan process (see rule 103.5) is complete, the starting player may
// take any such actions in any order. Then each other player in turn order
// may do the same." Two things set this shape apart from the others in
// opening_hand.go:
//
//   - It changes who takes turn one, so turn one must not have begun when it
//     is answered. ADR 0133 decision 3 runs the first step's entry hooks while
//     the opening-hand prompts are open; when a seat holds such a card the
//     close of the mulligan window instead leaves the cursor parked on turn
//     one's untap step (where Start put it), and the last answer runs the
//     entry hooks. The other opening-hand prompts are queued as before: an
//     answer that arms a trigger for an upkeep finds the untap step not yet
//     over and schedules it for the next upkeep, which is still the first.
//   - Its order matters: "you're not the starting player" is judged as each
//     player takes the action, so with several of these cards the last seat in
//     turn order to reveal one ends as the starting player. The engine asks
//     one seat at a time, in turn order from the original starting player,
//     and stops before coming back round to it. The prompt carries the
//     original starting player as data, so a table waiting on it is a restore
//     point and the hold needs no field: the cursor on turn one's untap step
//     after the mulligans is the hold.
//
// A seat that leaves the game while it is being asked drops the prompt; the
// leave path releases the hold (releaseHeldFirstStepLocked) so the game
// begins, and the seats after it are not asked: their window is the departed
// seat's to pass on, and the engine does not guess it.

// startingPlayerOffer is one seat's card that makes it the starting player.
type startingPlayerOffer struct {
	seat, card uuid.UUID
	name       string
}

// queueStartingPlayerOfferLocked asks one seat whether to reveal the card.
// Private to its chooser, as every opening-hand question is. `origin` is the
// starting player as the CR 103.6 window opened.
//
// Caller must hold g.mu.
func (g *Game) queueStartingPlayerOfferLocked(o startingPlayerOffer, origin uuid.UUID) {
	id, err := g.QueueConfirmKeyedForEffect(ConfirmPrompt{
		Chooser:      o.seat,
		Source:       o.card,
		Question:     fmt.Sprintf("Reveal %s from your opening hand and become the starting player?", o.name),
		AcceptLabel:  "Reveal it",
		DeclineLabel: "Keep it hidden",
	}, ConfirmThen{key: startingPlayerRevealKey}, []uuid.UUID{origin})
	if err != nil {
		g.releaseHeldFirstStepLocked()
		return
	}
	if _, c := g.findChoiceLocked(id); c != nil {
		c.private = true
	}
}

// startingPlayerRevealAnswer is the answer to a starting-player reveal. An
// on-disk key: never renamed, never reused. A yes from a seat that is still not
// the starting player, with the card still in hand, reveals the card and makes
// that seat the starting player. Either way the next seat in turn order that
// holds such a card is asked, and after the last one the game begins.
const startingPlayerRevealKey = "confirm/opening-hand-starting-player"

var _ = RegisterConfirmThen(startingPlayerRevealKey, func(g *Game, r ConfirmAnswer) error {
	p := g.playerByIDLocked(r.Chooser)
	if r.Accepted && p != nil && !p.Eliminated && p.Hand != nil && p.Seat != g.StartingSeat && g.firstStepHeldLocked() {
		if c, ok := g.cardInZoneLocked(p.Hand, r.Source); ok {
			g.RevealForEffect(RevealSpec{
				Player: r.Chooser,
				Source: r.Source,
				Reason: c.Name + " — revealed from an opening hand: " + p.Name + " becomes the starting player",
				Cards:  []uuid.UUID{r.Source},
			})
			g.becomeStartingSeatLocked(p.Seat)
		}
	}
	var origin uuid.UUID
	if len(r.Carry) > 0 {
		origin = r.Carry[0]
	}
	if p != nil {
		if next, ok := g.nextStartingPlayerOfferLocked(p.Seat, origin); ok {
			g.queueStartingPlayerOfferLocked(next, origin)
			return nil
		}
	}
	g.releaseHeldFirstStepLocked()
	return nil
})

// nextStartingPlayerOfferLocked is the next seat after `after`, in seat order
// and before coming back round to the seat of `origin`, that is not the
// starting player and holds a card with this action: its first such card.
//
// Caller must hold g.mu.
func (g *Game) nextStartingPlayerOfferLocked(after int, origin uuid.UUID) (startingPlayerOffer, bool) {
	n := len(g.Seats)
	if CatalogOpeningHand == nil || n == 0 {
		return startingPlayerOffer{}, false
	}
	stop := -1
	if o := g.playerByIDLocked(origin); o != nil {
		stop = o.Seat
	}
	for k := 1; k < n; k++ {
		i := (after + k) % n
		if i == stop {
			break
		}
		seat := g.Seats[i]
		if seat == nil || seat.Eliminated || seat.Hand == nil || i == g.StartingSeat {
			continue
		}
		for j := range seat.Hand.Cards {
			c := &seat.Hand.Cards[j]
			if act := CatalogOpeningHand(catalogKeyOf(c)); act != nil && act.BecomeStartingPlayer {
				return startingPlayerOffer{seat: seat.ID, card: c.InstanceID, name: c.Name}, true
			}
		}
	}
	return startingPlayerOffer{}, false
}

// becomeStartingSeatLocked makes `seat` the starting player before turn one
// has begun: it takes the first turn (Turn, the planar controller, the turn
// begun count Start credited) in place of the seat the roll chose.
//
// Caller must hold g.mu in write mode.
func (g *Game) becomeStartingSeatLocked(seat int) {
	old := g.StartingSeat
	if seat < 0 || seat >= len(g.Seats) {
		return
	}
	// CR 805.3 (ADR 0248 §7): a team plays first, on its primary seat.
	if seat = g.teamStartingSeatLocked(seat); seat == old {
		return
	}
	if p := g.Seats[old]; p != nil && p.TurnsBegun > 0 {
		p.TurnsBegun--
	}
	g.StartingSeat = seat
	g.Turn = newStartingTurn(seat)
	g.followActivePlayerAsPlanarControllerLocked()
	g.noteTurnBegunLocked(seat)
	g.layerVersion.Add(1)
}

// firstStepHeldLocked reports whether turn one is parked before its first
// step's entry hooks: the mulligans are over and the cursor is still on turn
// one's untap step, where Start put it. Nothing else leaves it there once the
// mulligan window has closed (a restarted game's tail has its own hold).
//
// Caller must hold g.mu.
func (g *Game) firstStepHeldLocked() bool {
	return g.State == StateActive && !g.MulligansOpen && g.OpeningRoll == nil && g.RestartTail == nil &&
		g.Turn.Seq == 1 && g.Turn.Step == StepUntap
}

// releaseHeldFirstStepLocked begins turn one when it is held and no
// starting-player question is still open.
//
// Caller must hold g.mu in write mode.
func (g *Game) releaseHeldFirstStepLocked() {
	if !g.firstStepHeldLocked() {
		return
	}
	for _, c := range g.PendingChoices {
		if c != nil && c.PickThen == startingPlayerRevealKey {
			return
		}
	}
	g.runStepEntryHooksLocked()
}
