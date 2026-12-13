package lobby

// scheduled_notify.go is ADR 0215 §9 (slice 6 of #3321): the lobby's half
// of the Scheduled games DMs. The schedule store tells the lobby every
// change it committed (SetOnChange); this file works out who it changed
// something for, and hands the notes to the notifier on a goroutine of
// their own. The notifier checks each person's switch and the rate
// window. A member with no account has no switches and is never
// messaged.

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/notify"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

// scheduleNotifier is the notifier's scheduled-table half. Satisfied by
// *notify.Notifier.
type scheduleNotifier interface {
	Scheduled(ctx context.Context, notes []notify.PlanNote)
}

// planNoteTimeout bounds one change's DMs.
const planNoteTimeout = 2 * time.Minute

// watchSchedule registers the lobby with the schedule store. Idempotent.
func (l *Lobby) watchSchedule(c Config) {
	if c.Schedule != nil {
		c.Schedule.SetOnChange(l.planChanged)
	}
}

// planChanged is the schedule store's change hook. It runs under the
// store's lock: it reads only its arguments and the lobby's notifier.
func (l *Lobby) planChanged(before, after schedule.Plan, was, now []schedule.RSVP) {
	l.mu.Lock()
	n, _ := l.events.(scheduleNotifier)
	l.mu.Unlock()
	if n == nil {
		return
	}
	notes := planNotes(before, after, was, now)
	if len(notes) == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), planNoteTimeout)
		defer cancel()
		n.Scheduled(ctx, notes)
	}()
}

// planNotes is who a change told something, and what (§9):
//
//   - a cancel before the doors: everyone on the list but the host;
//   - a move: everyone on the list but the host;
//   - doors-open: everyone holding a seat, the host included;
//   - otherwise, per person: a new reservation with a seat is "you have a
//     seat", and leaving the waitlist for a seat or a hold is "you're off
//     the waitlist".
func planNotes(before, after schedule.Plan, was, now []schedule.RSVP) []notify.PlanNote {
	id, err := uuid.Parse(after.ID)
	if err != nil {
		return nil
	}
	note := func(ev notify.PlanEvent, r schedule.RSVP) (notify.PlanNote, bool) {
		user, err := uuid.Parse(r.UserID)
		if err != nil || r.DiscordID == "" {
			return notify.PlanNote{}, false
		}
		return notify.PlanNote{
			Event: ev, User: user, DiscordID: r.DiscordID, Plan: id, Table: after.Name,
			Start: after.StartsAt, HeldUntil: r.HeldUntil,
		}, true
	}
	var out []notify.PlanNote
	every := func(ev notify.PlanEvent, keep func(schedule.RSVP) bool) {
		for _, r := range now {
			if keep(r) {
				if n, ok := note(ev, r); ok {
					out = append(out, n)
				}
			}
		}
	}
	onList := func(r schedule.RSVP) bool {
		return r.Source != schedule.SourceHost && (r.State == schedule.StateSeat || r.State == schedule.StateWaiting)
	}
	switch {
	case before.Status == schedule.StatusScheduled && after.Status == schedule.StatusCancelled:
		every(notify.PlanCancelled, onList)
		return out
	case before.Status == schedule.StatusScheduled && after.Status == schedule.StatusOpen:
		every(notify.PlanDoorsOpen, func(r schedule.RSVP) bool { return r.State == schedule.StateHeld })
		return out
	case !before.StartsAt.IsZero() && !before.StartsAt.Equal(after.StartsAt):
		every(notify.PlanMoved, onList)
		return out
	}
	prev := map[string]schedule.State{}
	for _, r := range was {
		prev[r.DiscordID] = r.State
	}
	for _, r := range now {
		if r.Source == schedule.SourceHost {
			continue
		}
		old, had := prev[r.DiscordID]
		seat := r.State == schedule.StateSeat || r.State == schedule.StateHeld
		switch {
		case seat && had && old == schedule.StateWaiting:
			if n, ok := note(notify.PlanPromoted, r); ok {
				out = append(out, n)
			}
		case seat && (!had || old == schedule.StateLapsed):
			if n, ok := note(notify.PlanSeat, r); ok {
				out = append(out, n)
			}
		}
	}
	return out
}
