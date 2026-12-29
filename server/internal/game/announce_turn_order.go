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
// Every such prompt also waits while a CR 903.9a commander_return question
// is open (#9496, ADR 0115 decision 3), whoever controls its ability. The
// question is a state-based action, and CR 704.3 performs those before any
// ability goes on the stack, so the targets are chosen once the commander
// has gone or stayed.
//
// Which prompts wait is read off the queue each time and stored nowhere.
// So a restored game needs no new field, and a choice that opens another
// announcement for an earlier player makes the later ones wait again (CR
// 101.4d).

// ErrEarlierPlayerChoosing refuses an answer to an announcement prompt
// that waits for a player earlier in turn order.
var ErrEarlierPlayerChoosing = errors.New("game: a player before you in turn order is still choosing for their triggered abilities")

// ErrCommanderReturnOpen refuses an answer to an announcement prompt that
// waits for a CR 903.9a question.
var ErrCommanderReturnOpen = errors.New("game: a commander's owner is still choosing whether it goes to the command zone")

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

// TriggerAnnouncers is the players who still have a triggered ability to
// announce, in APNAP order from the active player. The first is asked now
// and the rest wait. The order is the drain's (triggerDrainSeatsLocked),
// so under shared team turns the active team's players come before the
// other team's whichever way the turn order runs (CR 805.7, #8925).
// Caller must hold g.mu.
func (g *Game) TriggerAnnouncers() []uuid.UUID {
	open := map[uuid.UUID]bool{}
	for _, c := range g.PendingChoices {
		if who, ok := c.triggerAnnouncer(); ok {
			open[who] = true
		}
	}
	if len(open) == 0 {
		return nil
	}
	var out []uuid.UUID
	for _, s := range g.triggerDrainSeatsLocked() {
		if p := g.Seats[s]; p != nil && !p.Eliminated && open[p.ID] {
			out = append(out, p.ID)
		}
	}
	return out
}

// ChoiceWaitsFor is the player c waits for before it is asked: the first
// of TriggerAnnouncers, when c announces an ability of a player after
// them. uuid.Nil when c is asked now, which is every prompt that announces
// no trigger.
//
// While a commander_return question is open, every announcement waits for
// its commander's owner, who can be c's own chooser (#9496). That question
// announces no trigger, so it waits for nobody and its owner always has a
// move.
//
// A target pick with nothing on offer yet (trigger_target_timing.go) waits
// for whoever answers the prompt that holds the game before the boundary
// that fills it in, who can be its own chooser. So does any target pick
// while a resolution waits on one of its own prompts: it is answered at
// the boundary after it. Caller must hold g.mu.
func (g *Game) ChoiceWaitsFor(c *PendingChoice) uuid.UUID {
	mine, ok := c.triggerAnnouncer()
	if !ok {
		return uuid.Nil
	}
	if owner := g.commanderReturnChooserLocked(); owner != uuid.Nil {
		return owner
	}
	// A trigger raised inside a resolution that is now paused on one of
	// its own prompts is put on the stack, and its targets chosen, only
	// at the boundary after that resolution ends (CR 603.3, 603.3d), and
	// that boundary re-reads what the prompt offers (#809). Until then its
	// list is the board as the trigger fired, which can still hold what
	// left with it: Necromantic Selection's wipe pauses on its return
	// pick, and a dying Perilous Myr's prompt offered the creatures that
	// died beside it, which the dispatcher refused (data156).
	if c.Kind == PendingChoicePickTarget && g.resolutionOpen {
		if held := g.pausedResolutionChoiceLocked(); held != nil {
			return held.Chooser
		}
	}
	if c.Kind == PendingChoicePickTarget && len(c.PickTargetPlayers) == 0 && len(c.PickTargetCards) == 0 {
		for _, open := range g.PendingChoices {
			if _, announces := open.triggerAnnouncer(); open != nil && !announces && g.ChoicePromptBlocksTable(open) {
				return open.Chooser
			}
		}
	}
	order := g.TriggerAnnouncers()
	if len(order) == 0 || order[0] == mine {
		return uuid.Nil
	}
	return order[0]
}

// refuseWaitingChoiceLocked is the refusal of an answer to c while it
// waits: ErrCommanderReturnOpen for a CR 903.9a question, and
// ErrEarlierPlayerChoosing for a player.
// Caller must hold g.mu.
func (g *Game) refuseWaitingChoiceLocked(c *PendingChoice) error {
	if g.ChoiceWaitsFor(c) == uuid.Nil {
		return nil
	}
	if g.commanderReturnOpenLocked() {
		return ErrCommanderReturnOpen
	}
	return ErrEarlierPlayerChoosing
}
