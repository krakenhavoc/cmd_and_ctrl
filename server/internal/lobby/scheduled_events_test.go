package lobby

// Tests for scheduled_events.go (ADR 0215 §4, slice 4 of #3321): a
// scheduled table's Discord event, against a fake Discord. The plans are
// real (schedStack's database), and the manager is driven by Pass on the
// schedule's clock, never by its own goroutine.

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/discord"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/schedule"
)

const fakeBotID = "999"

// fakeEvents is Discord's events for one guild.
type fakeEvents struct {
	mu     sync.Mutex
	events map[string]*discord.Event
	calls  []string
	next   int
	// err, when set, is what every call answers.
	err error
	// interested is each event's Interested list, by event id.
	interested map[string][]string
}

func newFakeEvents() *fakeEvents {
	return &fakeEvents{events: map[string]*discord.Event{}, interested: map[string][]string{}}
}

func (f *fakeEvents) record(c string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, c)
	return f.err
}

func (f *fakeEvents) seen() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeEvents) reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = nil
}

func (f *fakeEvents) count(prefix string) int {
	n := 0
	for _, c := range f.seen() {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

func (f *fakeEvents) get(id string) discord.Event {
	f.mu.Lock()
	defer f.mu.Unlock()
	if e, ok := f.events[id]; ok {
		return *e
	}
	return discord.Event{}
}

func (f *fakeEvents) Create(_ context.Context, _ *http.Client, s discord.EventSpec) (string, error) {
	if err := f.record("create"); err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	id := fmt.Sprint(1000 + f.next)
	f.events[id] = &discord.Event{ID: id, CreatorID: fakeBotID, Name: s.Name, Description: s.Description,
		Location: s.Location, Start: s.Start, End: s.End, Status: discord.EventScheduled}
	return id, nil
}

func (f *fakeEvents) Modify(_ context.Context, _ *http.Client, id string, s discord.EventSpec, keepStart bool) error {
	if err := f.record("modify " + id); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.events[id]
	if !ok {
		return discord.ErrEventGone
	}
	if !e.Status.Live() {
		return discord.ErrEventFinished
	}
	e.Name, e.Description, e.Location, e.End = s.Name, s.Description, s.Location, s.End
	if !keepStart {
		e.Start = s.Start
	}
	return nil
}

func (f *fakeEvents) SetStatus(_ context.Context, _ *http.Client, id string, st discord.EventStatus) error {
	if err := f.record(fmt.Sprintf("status %s %d", id, st)); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if e, ok := f.events[id]; ok && e.Status.Live() {
		e.Status = st
	}
	return nil
}

func (f *fakeEvents) Get(_ context.Context, _ *http.Client, id string) (discord.Event, error) {
	if err := f.record("get " + id); err != nil {
		return discord.Event{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	e, ok := f.events[id]
	if !ok {
		return discord.Event{}, discord.ErrEventGone
	}
	return *e, nil
}

func (f *fakeEvents) List(context.Context, *http.Client) ([]discord.Event, error) {
	if err := f.record("list"); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []discord.Event
	for _, e := range f.events {
		// Discord lists the events still scheduled or active.
		if e.Status.Live() {
			out = append(out, *e)
		}
	}
	return out, nil
}

func (f *fakeEvents) Users(_ context.Context, _ *http.Client, id, after string) ([]string, error) {
	if err := f.record("users " + id); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, u := range f.interested[id] {
		if u > after {
			out = append(out, u)
		}
	}
	return out, nil
}

func (f *fakeEvents) BotUserID(context.Context, *http.Client) (string, error) {
	return fakeBotID, f.record("me")
}

// eventsStack is a schedule stack with the event mirror on a fake.
type eventsStack struct {
	*schedStack
	fake *fakeEvents
	mgr  *ScheduledEventManager
}

func newEventsStack(t *testing.T) *eventsStack {
	t.Helper()
	s := newSchedStack(t, nil)
	fake := newFakeEvents()
	clock := func() time.Time {
		s.mu.Lock()
		defer s.mu.Unlock()
		return s.now
	}
	mgr := newScheduledEventManager(fake, nil, s.cfg.Schedule, "https://cmd.example/", nil, nil, clock)
	s.lobby.SetScheduledEventManager(mgr)
	return &eventsStack{schedStack: s, fake: fake, mgr: mgr}
}

func (s *eventsStack) pass() { s.mgr.Pass(context.Background()) }

func (s *eventsStack) hostView(t *testing.T, plan string) scheduledView {
	t.Helper()
	code, raw := s.call(t, "GET", "/scheduled/"+plan, s.ann.tok, nil)
	if code != http.StatusOK {
		t.Fatalf("GET plan: %d %s", code, raw)
	}
	return s.view(t, raw)
}

func TestAScheduledTableBecomesADiscordEvent(t *testing.T) {
	s := newEventsStack(t)
	p := s.schedule(t, s.ann, map[string]any{"name": "Friday pod"})
	if got := s.hostView(t, p.ID).DiscordEvent; got != EventStatusPending {
		t.Errorf("before the pass: discord_event %q, want pending", got)
	}
	s.pass()
	plan := s.plan(t, p.ID)
	if plan.DiscordEventID == "" {
		t.Fatalf("no event id on the plan; calls %v", s.fake.seen())
	}
	ev := s.fake.get(plan.DiscordEventID)
	if ev.Name != "Friday pod" || ev.Location != "https://cmd.example/#/scheduled/"+p.ID {
		t.Errorf("event = %+v", ev)
	}
	if !ev.Start.Equal(plan.StartsAt) || !ev.End.Equal(plan.EndsAt()) {
		t.Errorf("times %v..%v, want %v..%v", ev.Start, ev.End, plan.StartsAt, plan.EndsAt())
	}
	for _, want := range []string{"Commander · 4 players · hosted by Ann", "Seats: 3 of 3 open",
		"Reserve a seat at the link below.", "held until 10 minutes after the start", ev.Location} {
		if !strings.Contains(ev.Description, want) {
			t.Errorf("description lacks %q:\n%s", want, ev.Description)
		}
	}
	if strings.Contains(ev.Description, "Interested") {
		t.Error("the description offers Interested before slice 5 makes it a reservation")
	}
	if got := s.hostView(t, p.ID).DiscordEvent; got != EventStatusPosted {
		t.Errorf("discord_event %q, want posted", got)
	}
	// Nobody but the host sees the status.
	code, raw := s.call(t, "GET", "/scheduled/"+p.ID, s.bea.tok, nil)
	if code != http.StatusOK || strings.Contains(raw, "discord_event") {
		t.Errorf("a non-host's view carries the event status: %d %s", code, raw)
	}

	// A pass with nothing changed makes no call.
	s.fake.reset()
	s.pass()
	if n := len(s.fake.seen()); n != 0 {
		t.Errorf("an idle pass made %d calls: %v", n, s.fake.seen())
	}

	// Reservations are coalesced into one edit per 30 seconds.
	s.reserve(t, p.ID, s.bea, s.cal)
	s.pass()
	if n := s.fake.count("modify"); n != 0 {
		t.Errorf("edited %d times inside the 30 seconds", n)
	}
	s.set(s.now.Add(eventEditEvery))
	s.pass()
	if n := s.fake.count("modify"); n != 1 {
		t.Fatalf("edits = %d, want 1: %v", n, s.fake.seen())
	}
	if d := s.fake.get(plan.DiscordEventID).Description; !strings.Contains(d, "Seats: 1 of 3 open") {
		t.Errorf("after two reservations:\n%s", d)
	}

	// Cancelling the plan cancels the event and lets go of it.
	if code, raw := s.call(t, "DELETE", "/scheduled/"+p.ID, s.ann.tok, nil); code != http.StatusOK {
		t.Fatalf("cancel: %d %s", code, raw)
	}
	s.pass()
	if st := s.fake.get(plan.DiscordEventID).Status; st != discord.EventCanceled {
		t.Errorf("event status after the cancel = %d", st)
	}
	if got := s.plan(t, p.ID); got.DiscordEventID != "" {
		t.Errorf("the cancelled plan still holds event %q", got.DiscordEventID)
	}
}

func TestTheEventMovesToTheTableAndCompletesWithIt(t *testing.T) {
	s := newEventsStack(t)
	p := s.schedule(t, s.ann, map[string]any{"players": 3})
	s.pass()
	if s.plan(t, p.ID).DiscordEventID == "" {
		t.Fatal("no event")
	}
	s.reserve(t, p.ID, s.bea)
	s.set(s.plan(t, p.ID).DoorsOpenAt())
	s.tick()
	plan := s.plan(t, p.ID)
	if plan.Status != schedule.StatusOpen || plan.GameID == "" {
		t.Fatalf("at doors-open: %s %q", plan.Status, plan.GameID)
	}
	gameID := uuid.MustParse(plan.GameID)
	s.pass()
	if st := s.fake.get(plan.DiscordEventID).Status; st != discord.EventScheduled {
		t.Errorf("an open table's event = %d, want still scheduled", st)
	}
	games, err := s.cfg.Schedule.GameEventIDs(context.Background())
	if err != nil || games[gameID.String()] != plan.DiscordEventID {
		t.Fatalf("games.discord_event_id = %v, %v; want %s", games, err, plan.DiscordEventID)
	}
	// The game ends after the start: the event is completed.
	s.set(plan.StartsAt.Add(30 * time.Minute))
	if err := s.lobby.Delete(gameID); err != nil {
		t.Fatal(err)
	}
	s.pass()
	if st := s.fake.get(plan.DiscordEventID).Status; st != discord.EventCompleted {
		t.Errorf("event status after the game went = %d, want completed; calls %v", st, s.fake.seen())
	}
	games, _ = s.cfg.Schedule.GameEventIDs(context.Background())
	if _, ok := games[gameID.String()]; ok {
		t.Error("the table still holds the completed event")
	}
}

func TestAnEventDeletedInDiscordCancelsThePlan(t *testing.T) {
	s := newEventsStack(t)
	p := s.schedule(t, s.ann, nil)
	s.pass()
	ev := s.plan(t, p.ID).DiscordEventID
	s.fake.mu.Lock()
	delete(s.fake.events, ev)
	s.fake.mu.Unlock()

	// Only the full pass lists the guild's events.
	s.set(s.now.Add(eventFullEvery))
	s.pass()
	got := s.plan(t, p.ID)
	if got.Status != schedule.StatusCancelled || got.DiscordEventID != "" {
		t.Errorf("plan = %s, event %q; want cancelled with no event", got.Status, got.DiscordEventID)
	}
	if n := s.fake.count("create"); n != 1 {
		t.Errorf("the event was made again: %d creates", n)
	}
}

func TestAnEditInDiscordIsPutBack(t *testing.T) {
	s := newEventsStack(t)
	p := s.schedule(t, s.ann, map[string]any{"name": "Friday pod"})
	s.pass()
	ev := s.plan(t, p.ID).DiscordEventID
	s.fake.mu.Lock()
	s.fake.events[ev].Name = "Free nitro"
	s.fake.mu.Unlock()

	s.set(s.now.Add(eventFullEvery))
	s.pass()
	if name := s.fake.get(ev).Name; name != "Friday pod" {
		t.Errorf("name = %q, want it put back", name)
	}
	if got := s.plan(t, p.ID); got.Status != schedule.StatusScheduled {
		t.Errorf("an edit changed the plan: %s", got.Status)
	}
}

func TestOrphanedEventsOfTheBotAreEnded(t *testing.T) {
	s := newEventsStack(t)
	s.fake.events["1"] = &discord.Event{ID: "1", CreatorID: fakeBotID, Status: discord.EventScheduled}
	s.fake.events["2"] = &discord.Event{ID: "2", CreatorID: fakeBotID, Status: discord.EventActive}
	s.fake.events["3"] = &discord.Event{ID: "3", CreatorID: "someone", Status: discord.EventScheduled}
	p := s.schedule(t, s.ann, nil)
	s.pass()
	ours := s.plan(t, p.ID).DiscordEventID
	if st := s.fake.get("1").Status; st != discord.EventCanceled {
		t.Errorf("an orphan not yet begun = %d, want cancelled", st)
	}
	if st := s.fake.get("2").Status; st != discord.EventCompleted {
		t.Errorf("an orphan already begun = %d, want completed", st)
	}
	if st := s.fake.get("3").Status; st != discord.EventScheduled {
		t.Errorf("someone else's event was touched: %d", st)
	}
	if st := s.fake.get(ours).Status; st != discord.EventScheduled {
		t.Errorf("the plan's own event was ended: %d", st)
	}
}

func TestAMissingPermissionLeavesThePlanAlone(t *testing.T) {
	s := newEventsStack(t)
	s.fake.err = discord.ErrEventsForbidden
	p := s.schedule(t, s.ann, nil)
	s.pass()
	if got := s.hostView(t, p.ID).DiscordEvent; got != EventStatusUnavailable {
		t.Errorf("discord_event = %q, want unavailable", got)
	}
	if got := s.plan(t, p.ID); got.Status != schedule.StatusScheduled {
		t.Errorf("plan = %s", got.Status)
	}
	// Not tried again until the next full pass.
	s.fake.reset()
	s.set(s.now.Add(time.Minute))
	s.pass()
	if n := s.fake.count("create"); n != 0 {
		t.Errorf("retried a 403 on a quick pass: %v", s.fake.seen())
	}
	// The owner turns Create Events on.
	s.fake.err = nil
	s.set(s.now.Add(eventFullEvery))
	s.pass()
	if s.plan(t, p.ID).DiscordEventID == "" {
		t.Errorf("not made once allowed: %v", s.fake.seen())
	}
	if got := s.hostView(t, p.ID).DiscordEvent; got != EventStatusPosted {
		t.Errorf("discord_event = %q, want posted", got)
	}
}

func TestCommunitySaysWhetherScheduledEventsAreOn(t *testing.T) {
	read := func(t *testing.T, s *schedStack) bool {
		t.Helper()
		resp := doGet(t, s.srv, "/community", "")
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		var out communityResponse
		if err := json.Unmarshal(raw, &out); err != nil {
			t.Fatalf("decode %s: %v", raw, err)
		}
		return out.ScheduledEvents
	}
	if read(t, newSchedStack(t, nil)) {
		t.Error("scheduled_events true with the mirror off")
	}
	if !read(t, newEventsStack(t).schedStack) {
		t.Error("scheduled_events false with the mirror on")
	}
}
