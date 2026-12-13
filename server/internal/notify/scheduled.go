package notify

// scheduled.go is ADR 0215 §9 (slice 6 of #3321): the fourth switch,
// Scheduled games. The lobby tells the Notifier when a scheduled table
// changes for someone on its list, and the Notifier sends at once,
// whether or not the person is away: a plan has no table to be away
// from. ADR 0162's limit of one DM per person per table per Window
// applies, keyed by the plan. Times are Discord timestamps, which each
// reader sees in their own zone.

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// PlanEvent is what happened to a scheduled table for one person.
type PlanEvent int

const (
	// PlanSeat: they have a seat (a reservation made while one was free).
	PlanSeat PlanEvent = iota + 1
	// PlanPromoted: they moved off the waitlist, before or after the
	// doors opened.
	PlanPromoted
	// PlanDoorsOpen: the table opened, and their seat is held until.
	PlanDoorsOpen
	// PlanMoved: the start moved.
	PlanMoved
	// PlanCancelled: the plan was cancelled.
	PlanCancelled
)

// PlanNote is one scheduled-table DM to send.
type PlanNote struct {
	Event PlanEvent
	// User is the account to message: only a person with an account has
	// switches, so a member with no account is never messaged.
	User uuid.UUID
	// DiscordID is where the DM goes.
	DiscordID string
	// Plan is the scheduled table's id, the rate window's key.
	Plan  uuid.UUID
	Table string
	// Start is the plan's start; HeldUntil the end of the person's hold.
	Start, HeldUntil time.Time
}

// planMessage is the DM for n, with the plan's page as link.
func planMessage(n PlanNote, link string) string {
	name := flatten(n.Table)
	switch n.Event {
	case PlanSeat:
		return fmt.Sprintf("You have a seat at **%s**, <t:%d:F>. %s", name, n.Start.Unix(), link)
	case PlanPromoted:
		return fmt.Sprintf("You're off the waitlist for **%s**: you have a seat, <t:%d:F>. %s", name, n.Start.Unix(), link)
	case PlanDoorsOpen:
		return fmt.Sprintf("**%s** opens now. Your seat is held until <t:%d:t>. %s", name, n.HeldUntil.Unix(), link)
	case PlanMoved:
		return fmt.Sprintf("**%s** moved to <t:%d:F>. %s", name, n.Start.Unix(), link)
	case PlanCancelled:
		return fmt.Sprintf("**%s** was cancelled. %s", name, link)
	}
	return ""
}

// planURL is the client's route for a scheduled table.
func planURL(base string, plan uuid.UUID) string {
	return fmt.Sprintf("%s/#/scheduled/%s", strings.TrimRight(base, "/"), plan)
}

// Scheduled sends the DMs in notes, each to a person whose Scheduled
// games switch is on and who has not been messaged about that plan in
// the last Window. It runs on the caller's goroutine; the lobby calls it
// on one of its own, never under a lock.
func (n *Notifier) Scheduled(ctx context.Context, notes []PlanNote) {
	now := n.cfg.Now()
	for _, note := range notes {
		if note.User == uuid.Nil || note.DiscordID == "" {
			continue
		}
		prefs, err := n.cfg.Store.Get(ctx, note.User)
		if err != nil {
			n.log.Warn("notify: reading a person's switches failed", "kind", string(KindScheduled), "err", err)
			continue
		}
		if !prefs.Wants(KindScheduled) || !n.claim(note.User, note.Plan, now) {
			continue
		}
		content := planMessage(note, planURL(n.cfg.BaseURL, note.Plan))
		if content == "" {
			continue
		}
		n.sendTo(ctx, now, note.User, note.DiscordID, note.Plan, content)
	}
}

// sendTo is send for a known Discord id, with one person's switches.
func (n *Notifier) sendTo(ctx context.Context, now time.Time, user uuid.UUID, recipient string, plan uuid.UUID, content string) {
	ctx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	active := map[uuid.UUID]Prefs{user: {}}
	n.deliver(ctx, now, active, user, plan, KindScheduled, recipient, content)
}
