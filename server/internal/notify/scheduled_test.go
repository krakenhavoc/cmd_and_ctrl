package notify

// Tests for scheduled.go (ADR 0215 §9): the Scheduled games DMs.

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/discord"
)

func TestScheduledDMsGoOnlyToThoseWhoAskedOncePerWindow(t *testing.T) {
	w := newWorld(t)
	bea, cal := uuid.New(), uuid.New()
	w.store.prefs[bea] = Prefs{Scheduled: true}
	w.store.prefs[cal] = Prefs{Turn: true}
	plan := uuid.New()
	start := time.Date(2026, 12, 18, 19, 30, 0, 0, time.UTC)
	notes := []PlanNote{
		{Event: PlanSeat, User: bea, DiscordID: "d-bea", Plan: plan, Table: "Friday *pod*", Start: start},
		{Event: PlanSeat, User: cal, DiscordID: "d-cal", Plan: plan, Table: "Friday *pod*", Start: start},
		{Event: PlanSeat, User: uuid.Nil, DiscordID: "d-nobody", Plan: plan, Table: "x", Start: start},
	}
	w.n.Scheduled(context.Background(), notes)
	if len(w.sender.sent) != 1 || w.sender.sent[0].to != "d-bea" {
		t.Fatalf("sent = %+v, want one DM to Bea", w.sender.sent)
	}
	got := w.sender.sent[0].content
	want := "You have a seat at **Friday pod**, <t:" + strconv.FormatInt(start.Unix(), 10) + ":F>. https://cmd.example/#/scheduled/" + plan.String()
	if got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
	// The window: one DM per person per plan per 10 minutes.
	w.n.Scheduled(context.Background(), []PlanNote{{Event: PlanMoved, User: bea, DiscordID: "d-bea", Plan: plan, Table: "x", Start: start}})
	if len(w.sender.sent) != 1 {
		t.Errorf("a second DM inside the window: %+v", w.sender.sent)
	}
	w.clock.advance(Window)
	w.n.Scheduled(context.Background(), []PlanNote{{Event: PlanCancelled, User: bea, DiscordID: "d-bea", Plan: plan, Table: "x"}})
	if len(w.sender.sent) != 2 || !strings.Contains(w.sender.sent[1].content, "was cancelled") {
		t.Errorf("after the window: %+v", w.sender.sent)
	}
}

func TestScheduledRefusalStopsTheSwitch(t *testing.T) {
	w := newWorld(t)
	bea := uuid.New()
	w.store.prefs[bea] = Prefs{Scheduled: true}
	w.sender.errs = []error{discord.ErrDMRefused}
	w.n.Scheduled(context.Background(), []PlanNote{{Event: PlanDoorsOpen, User: bea, DiscordID: "d-bea", Plan: uuid.New(),
		Table: "x", HeldUntil: time.Now()}})
	if w.store.prefs[bea].DMFailedAt.IsZero() {
		t.Error("a refused DM was not recorded")
	}
}

func TestPlanMessages(t *testing.T) {
	at := time.Unix(1800000000, 0)
	for ev, want := range map[PlanEvent]string{
		PlanSeat:      "You have a seat at **T**, <t:1800000000:F>. L",
		PlanPromoted:  "You're off the waitlist for **T**: you have a seat, <t:1800000000:F>. L",
		PlanDoorsOpen: "**T** opens now. Your seat is held until <t:1800000000:t>. L",
		PlanMoved:     "**T** moved to <t:1800000000:F>. L",
		PlanCancelled: "**T** was cancelled. L",
	} {
		if got := planMessage(PlanNote{Event: ev, Table: "T", Start: at, HeldUntil: at}, "L"); got != want {
			t.Errorf("%d: %q, want %q", ev, got, want)
		}
	}
}
