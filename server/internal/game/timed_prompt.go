package game

// timed_prompt.go — seam S9-09 (#6479, owner answer Q11 (a)): a short
// timed prompt, "you have ten seconds to search your library and reveal a
// card ...".
//
// S8-20 (wall_timer_end.go) fires a card's real-time timer when it runs
// out on the table clock, from the lobby's away tick, and shows every
// timer on its player's seat. A timed prompt is one of those timers with
// WallTimer.Prompt naming the pending choice it bounds:
//
//   - It starts as the prompt opens (SearchLibrarySpec.TimeLimit for a
//     search), so the seat's marker counts the seconds down and the
//     chooser's sheet shows the same countdown (the wire's
//     WallTimerView.prompt_id).
//   - It stops, and leaves the seat, when the prompt leaves the queue for
//     any reason (removeChoiceAtLocked): answered in time, withdrawn, or
//     timed out.
//   - When it runs out (FireEndedWallTimers), the prompt is answered as
//     time running out. For a search that is a search that found nothing
//     (CR 701.23b): the library is still shuffled and the rest of the
//     effect runs, told no card was found. An answer that arrives after
//     the table clock says time is up, before the tick has noticed, is
//     turned into the same thing (ResolveSearchLibrary), so a pick sent
//     late never counts.
//
// The table clock stands still while the table is paused or a seat is
// disconnected (S7-27), so a timed prompt does too. Everything is data:
// a timer's Prompt field. No route from Game to a func.

import (
	"time"

	"github.com/google/uuid"
)

// startPromptTimerLocked starts the timer that bounds prompt, for
// controller, from the card source.
//
// Caller must hold g.mu in write mode.
func (g *Game) startPromptTimerLocked(controller, source, prompt uuid.UUID, length time.Duration) {
	id, err := g.StartWallTimerForEffect(controller, source, length)
	if err != nil {
		return
	}
	for i := range g.WallTimers {
		if g.WallTimers[i].ID == id {
			g.WallTimers[i].Prompt = prompt
			return
		}
	}
}

// stopPromptTimerLocked removes the timer that bounds prompt, if any.
//
// Caller must hold g.mu in write mode.
func (g *Game) stopPromptTimerLocked(prompt uuid.UUID) {
	if prompt == uuid.Nil {
		return
	}
	for i := range g.WallTimers {
		if g.WallTimers[i].Prompt == prompt {
			g.WallTimers = append(g.WallTimers[:i:i], g.WallTimers[i+1:]...)
			return
		}
	}
}

// PromptTimerLocked is the timer that bounds prompt: ok is false for a
// prompt that is not timed.
//
// Caller must hold g.mu (read or write).
func (g *Game) PromptTimerLocked(prompt uuid.UUID) (WallTimer, bool) {
	if prompt == uuid.Nil {
		return WallTimer{}, false
	}
	for _, t := range g.WallTimers {
		if t.Prompt == prompt {
			return t, true
		}
	}
	return WallTimer{}, false
}

// PromptTimedOutLocked reports whether prompt is timed and its time has
// run out on the table clock.
//
// Caller must hold g.mu (read or write).
func (g *Game) PromptTimedOutLocked(prompt uuid.UUID) bool {
	t, ok := g.PromptTimerLocked(prompt)
	return ok && g.WallTimerEndedLocked(t.ID)
}

// timeOutPromptLocked answers prompt as time running out and takes it off
// the queue. A prompt no longer queued is left alone.
//
// A search finds nothing (CR 701.23b): the library is shuffled and the
// rest of the effect runs with no card, exactly as the empty answer to
// ResolveSearchLibrary. A "you may search" still undecided, or an
// and/or search still asking which zones, never began: it ends as the
// declined search does, with only the rest of the effect. Any other kind
// is withdrawn with its no-choice outcome (dropChoiceLocked).
//
// Caller must hold g.mu in write mode.
func (g *Game) timeOutPromptLocked(prompt uuid.UUID) {
	idx := g.choiceIndexLocked(prompt)
	if idx < 0 {
		return
	}
	choice := g.PendingChoices[idx]
	if choice.Kind != PendingChoiceSearchLibrary || choice.searchResume == nil {
		g.dropChoiceLocked(idx)
		return
	}
	frame := choice.searchResume
	spec := frame.spec()
	g.dequeueChoiceLocked(idx)
	var err error
	if frame.undecided || frame.zones == searchZonesAsking {
		if !spec.ThenTail.IsZero() {
			err = g.runSearchThenLocked(spec, nil)
		}
	} else if p := g.playerByIDLocked(spec.libraryOwnerID()); p != nil {
		err = g.executeSearchTakeLocked(spec, p, nil, frame.zones)
	}
	if err != nil {
		g.EmitEvent(Event{
			Kind:     EventEffectError,
			Actor:    choice.Chooser,
			Source:   choice.Source,
			ErrorMsg: err.Error(),
		})
	}
}
