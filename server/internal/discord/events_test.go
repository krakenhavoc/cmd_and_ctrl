package discord

// Tests for events.go (ADR 0215 §4). Everything runs against the
// httptest.Server voice_test.go stands up for Discord's REST API.

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func newEventsStub(t *testing.T) (*voiceStub, Events) {
	t.Helper()
	stub, _ := newVoiceStub(t)
	return stub, Events{Token: testToken, GuildID: testGuild, On: true}
}

func sampleSpec() EventSpec {
	return EventSpec{
		Name:        "  Friday pod  ",
		Description: "Commander · 4 players",
		Location:    "https://cmd.example/#/scheduled/p1",
		Start:       time.Date(2026, 12, 18, 19, 30, 0, 0, time.UTC),
		End:         time.Date(2026, 12, 18, 22, 30, 0, 0, time.UTC),
	}
}

func TestEventsFromEnv(t *testing.T) {
	cases := []struct {
		name        string
		vals        map[string]string
		wantErr     string
		wantEnabled bool
		wantMissing bool
	}{
		{name: "unset is off", vals: map[string]string{CommunityGuildEnv: testGuild, BotTokenEnv: testToken}},
		{name: "0 is off", vals: map[string]string{ScheduledEventsEnv: "0", CommunityGuildEnv: testGuild, BotTokenEnv: testToken}},
		{name: "1, the guild and the token is on",
			vals:        map[string]string{ScheduledEventsEnv: " 1 ", CommunityGuildEnv: testGuild, BotTokenEnv: testToken},
			wantEnabled: true},
		{name: "no token is off but boots",
			vals:        map[string]string{ScheduledEventsEnv: "1", CommunityGuildEnv: testGuild},
			wantMissing: true},
		{name: "the switch without the guild fails",
			vals:    map[string]string{ScheduledEventsEnv: "1", BotTokenEnv: testToken},
			wantErr: CommunityGuildEnv},
		{name: "a malformed guild fails",
			vals:    map[string]string{ScheduledEventsEnv: "1", CommunityGuildEnv: "c2"},
			wantErr: CommunityGuildEnv},
		{name: "a switch that is not 1 or 0 fails",
			vals:    map[string]string{ScheduledEventsEnv: "maybe", CommunityGuildEnv: testGuild},
			wantErr: ScheduledEventsEnv},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e, err := EventsFromEnv(env(tc.vals))
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want one naming %s", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			if e.Enabled() != tc.wantEnabled || e.MissingToken() != tc.wantMissing {
				t.Errorf("Enabled %v MissingToken %v, want %v %v", e.Enabled(), e.MissingToken(), tc.wantEnabled, tc.wantMissing)
			}
		})
	}
}

func TestEventsOffNeverCallsDiscord(t *testing.T) {
	stub, _ := newEventsStub(t)
	off := Events{GuildID: testGuild, On: true} // no token
	ctx := context.Background()
	if _, err := off.Create(ctx, nil, sampleSpec()); !errors.Is(err, ErrEventsNotConfigured) {
		t.Errorf("Create err = %v", err)
	}
	if _, err := off.List(ctx, nil); !errors.Is(err, ErrEventsNotConfigured) {
		t.Errorf("List err = %v", err)
	}
	if err := off.SetStatus(ctx, nil, "1", EventCanceled); !errors.Is(err, ErrEventsNotConfigured) {
		t.Errorf("SetStatus err = %v", err)
	}
	if n := len(stub.seen()); n != 0 {
		t.Errorf("%d calls reached Discord with events off", n)
	}
}

func TestEventsCreateIsAnExternalGuildOnlyEvent(t *testing.T) {
	stub, e := newEventsStub(t)
	stub.answer("POST", "/guilds/"+testGuild+"/scheduled-events", http.StatusOK, `{"id":"700"}`)

	id, err := e.Create(context.Background(), nil, sampleSpec())
	if err != nil || id != "700" {
		t.Fatalf("Create = %q, %v", id, err)
	}
	c := stub.seen()[0]
	if c.Auth != "Bot "+testToken || c.Reason != eventsAuditReason {
		t.Errorf("auth %q, reason %q", c.Auth, c.Reason)
	}
	b := c.Body
	if b["entity_type"] != float64(3) || b["privacy_level"] != float64(2) {
		t.Errorf("entity_type %v privacy_level %v, want 3 and 2", b["entity_type"], b["privacy_level"])
	}
	if b["name"] != "Friday pod" {
		t.Errorf("name = %v, want it trimmed", b["name"])
	}
	if b["scheduled_start_time"] != "2026-12-18T19:30:00Z" || b["scheduled_end_time"] != "2026-12-18T22:30:00Z" {
		t.Errorf("times = %v .. %v", b["scheduled_start_time"], b["scheduled_end_time"])
	}
	md, _ := b["entity_metadata"].(map[string]any)
	if md["location"] != "https://cmd.example/#/scheduled/p1" {
		t.Errorf("location = %v", md["location"])
	}
	if _, ok := b["status"]; ok {
		t.Error("a create must not send a status")
	}
}

func TestEventsModifyKeepsAnActiveEventsStart(t *testing.T) {
	stub, e := newEventsStub(t)
	stub.answer("PATCH", "/guilds/"+testGuild+"/scheduled-events/700", http.StatusOK, `{"id":"700"}`)
	if err := e.Modify(context.Background(), nil, "700", sampleSpec(), true); err != nil {
		t.Fatal(err)
	}
	b := stub.seen()[0].Body
	if _, ok := b["scheduled_start_time"]; ok {
		t.Error("keepStart sent a start")
	}
	if b["scheduled_end_time"] != "2026-12-18T22:30:00Z" {
		t.Errorf("end = %v", b["scheduled_end_time"])
	}
}

func TestEventsCutToDiscordsLimits(t *testing.T) {
	s := sampleSpec()
	s.Name = strings.Repeat("n", 150)
	s.Description = strings.Repeat("d", 1500)
	s.Name = strings.Repeat("é", 150)
	c := s.clean()
	if len([]rune(c.Name)) != maxEventName || len([]rune(c.Description)) != maxEventDescription {
		t.Errorf("name %d runes, description %d", len([]rune(c.Name)), len([]rune(c.Description)))
	}
	if (EventSpec{Name: "  "}).clean().Name != "Table" {
		t.Error("a blank name is not Table")
	}
}

func TestEventsErrors(t *testing.T) {
	path := "/guilds/" + testGuild + "/scheduled-events/700"
	cases := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{"403 is the missing permission", http.StatusForbidden, `{"code":50013}`, ErrEventsForbidden},
		{"404 unknown event is gone", http.StatusNotFound, `{"code":10070}`, ErrEventGone},
		{"404 anything else is the guild", http.StatusNotFound, `{"code":10004}`, ErrEventsGuildNotFound},
		{"400 on a change is finished", http.StatusBadRequest, `{"code":180000}`, ErrEventFinished},
		{"5xx is unavailable", http.StatusBadGateway, ``, ErrVoiceUnavailable},
		{"429 is rate limited", http.StatusTooManyRequests, `{"retry_after":2}`, ErrVoiceRateLimited},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stub, e := newEventsStub(t)
			stub.answer("PATCH", path, tc.status, tc.body)
			err := e.Modify(context.Background(), nil, "700", sampleSpec(), false)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestEventsSetStatusOnAnEndedEventIsSuccess(t *testing.T) {
	for _, body := range []string{`{"code":10070}`, `{"code":180000}`} {
		stub, e := newEventsStub(t)
		status := http.StatusNotFound
		if strings.Contains(body, "180000") {
			status = http.StatusBadRequest
		}
		stub.answer("PATCH", "/guilds/"+testGuild+"/scheduled-events/700", status, body)
		if err := e.SetStatus(context.Background(), nil, "700", EventCompleted); err != nil {
			t.Errorf("%s: err = %v, want nil", body, err)
		}
		if got := stub.seen()[0].Body["status"]; got != float64(EventCompleted) {
			t.Errorf("status sent = %v", got)
		}
	}
}

func TestEventsListAndUsers(t *testing.T) {
	stub, e := newEventsStub(t)
	stub.answer("GET", "/guilds/"+testGuild+"/scheduled-events", http.StatusOK, `[
		{"id":"700","creator_id":"9","name":"Friday pod","description":"x","status":1,
		 "scheduled_start_time":"2026-12-18T19:30:00+00:00","scheduled_end_time":"2026-12-18T22:30:00+00:00",
		 "entity_metadata":{"location":"https://cmd.example/#/scheduled/p1"}},
		{"id":"701","creator_id":"8","name":"Someone else's","status":2}]`)
	stub.answer("GET", "/guilds/"+testGuild+"/scheduled-events/700/users", http.StatusOK,
		`[{"user":{"id":"11"}},{"user":{"id":"12"}}]`)
	stub.answer("GET", "/users/@me", http.StatusOK, `{"id":"9"}`)

	evs, err := e.List(context.Background(), nil)
	if err != nil || len(evs) != 2 {
		t.Fatalf("List = %v, %v", evs, err)
	}
	if evs[0].CreatorID != "9" || evs[0].Status != EventScheduled || evs[0].Location != "https://cmd.example/#/scheduled/p1" {
		t.Errorf("event 0 = %+v", evs[0])
	}
	spec := sampleSpec()
	spec.Description = "x"
	if !evs[0].Matches(spec) {
		t.Errorf("event 0 should match %+v", spec)
	}
	spec.Description = "y"
	if evs[0].Matches(spec) {
		t.Error("a changed description still matches")
	}
	ids, err := e.Users(context.Background(), nil, "700", "10")
	if err != nil || len(ids) != 2 || ids[0] != "11" {
		t.Errorf("Users = %v, %v", ids, err)
	}
	me, err := e.BotUserID(context.Background(), nil)
	if err != nil || me != "9" {
		t.Errorf("BotUserID = %q, %v", me, err)
	}
}
