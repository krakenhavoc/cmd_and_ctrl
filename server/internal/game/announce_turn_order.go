package game

import (
	"errors"

	"github.com/google/uuid"
)

// announce_turn_order.go — #7468, the owner's decision of 2026-12-23.
// Each player, in APNAP order, puts their triggered abilities on the
// stack (CR 603.3b), choosing modes and targets as they do (CR 603.3c,
// 603.3d), and a player knows the choices of the players before them (CR
// 101.4b). The harvest queues every player's announcement prompt at once,
// so a prompt whose ability's controller comes after another who is still
// announcing waits: the view and the enumerator leave it out, and an
// answer to it is refused.
//
// Which prompts wait is read off the queue each time and stored nowhere.
// So a restored game needs no new field, and a choice that opens another
// announcement for an earlier player makes the later ones wait again (CR
// 101.4d).

// ErrEarlierPlayerChoosing refuses an answer to an announcement prompt
// that waits for a player earlier in turn order.
var ErrEarlierPlayerChoosing = errors.New("game: a player before you in turn order is still choosing for their triggered abilities")

// triggerAnnouncer is the controller of the triggered ability c is
// announcing (its "you may", modes, targets or a doubler's additional
// taps), who takes a turn in APNAP order whoever answers the prompt, and
// whether c is such a prompt at all.
func (c *PendingChoice) triggerAnnouncer() (uuid.UUID, bool) {
	var source uuid.UUID
	switch {
	case c == nil:
		return uuid.Nil, false
	case c.triggerResume != nil:
		source = c.triggerResume.source.Controller
	case c.modePickResume != nil:
		source = c.modePickResume.source.Controller
	case c.pickTargetResume != nil:
		source = c.pickTargetResume.source.Controller
	case c.triggerExtra != nil:
		source = c.triggerExtra.source.Controller
	default:
		return uuid.Nil, false
	}
	if source == uuid.Nil {
		source = c.Chooser
	}
	return source, true
}

// ChoiceWaitsFor is the player c waits for before it is asked: the first
// in APNAP order from the active player who still has a triggered ability
// to announce, when c announces one for a player after them. uuid.Nil
// when c is asked now, which is every prompt that announces no trigger.
// Caller must hold g.mu.
func (g *Game) ChoiceWaitsFor(c *PendingChoice) uuid.UUID {
	mine, ok := c.triggerAnnouncer()
	if !ok {
		return uuid.Nil
	}
	open := map[uuid.UUID]bool{}
	for _, o := range g.PendingChoices {
		if who, ok := o.triggerAnnouncer(); ok {
			open[who] = true
		}
	}
	if len(open) < 2 {
		return uuid.Nil
	}
	for _, seat := range g.apnapSeatsExceptLocked(uuid.Nil) {
		if seat == mine {
			return uuid.Nil
		}
		if open[seat] {
			return seat
		}
	}
	return uuid.Nil
}

// refuseWaitingChoiceLocked is ErrEarlierPlayerChoosing when c waits.
// Caller must hold g.mu.
func (g *Game) refuseWaitingChoiceLocked(c *PendingChoice) error {
	if g.ChoiceWaitsFor(c) != uuid.Nil {
		return ErrEarlierPlayerChoosing
	}
	return nil
}
