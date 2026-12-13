package bot

// Tests for schedule.go (ADR 0215 §2, slice 7): /c2-schedule's parsing,
// its calls to the server as the invoker, and its autocompletes. The
// caps and the account check are the server's, tested in
// lobby/scheduled_bot_test.go.

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bwmarrin/discordgo"
)

type schedAPI struct {
	mu       sync.Mutex
	got      []string
	lastBody map[string]any
	status   int
}

func newSchedAPI(t *testing.T) (*schedAPI, *httptest.Server) {
	t.Helper()
	f := &schedAPI{status: http.StatusCreated}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /admin/login", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"token": "bot-session"})
	})
	record := func(r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.got = append(f.got, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		f.lastBody = nil
		_ = json.NewDecoder(r.Body).Decode(&f.lastBody)
	}
	mux.HandleFunc("GET /scheduled", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		_ = json.NewEncoder(w).Encode(map[string]any{"last_zone": "Europe/London", "plans": []map[string]any{
			{"id": "p1", "name": "Friday pod", "starts_at": 1797600000000, "players": 4, "status": "scheduled",
				"open_seats": 2, "waitlist": 1, "is_host": true},
			{"id": "p2", "name": "Someone's", "starts_at": 1797600000000, "players": 4, "status": "scheduled"},
		}})
	})
	mux.HandleFunc("POST /scheduled", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		f.mu.Lock()
		status := f.status
		f.mu.Unlock()
		w.WriteHeader(status)
		if status >= 300 {
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "You have 3 upcoming scheduled tables. Cancel one to schedule another."})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "p9", "name": "Friday pod", "host": "Ann", "starts_at": 1797600000000, "players": 4})
	})
	mux.HandleFunc("DELETE /scheduled/{id}", func(w http.ResponseWriter, r *http.Request) {
		record(r)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": r.PathValue("id"), "name": "Friday pod"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return f, srv
}

func schedInteraction(sub string, opts ...*discordgo.ApplicationCommandInteractionDataOption) (*discordgo.InteractionCreate, discordgo.ApplicationCommandInteractionData) {
	i := &discordgo.InteractionCreate{Interaction: &discordgo.Interaction{
		GuildID: syncGuild, Member: &discordgo.Member{User: &discordgo.User{ID: memberID}},
	}}
	data := discordgo.ApplicationCommandInteractionData{Name: CmdSchedule, Options: []*discordgo.ApplicationCommandInteractionDataOption{
		{Name: sub, Type: discordgo.ApplicationCommandOptionSubCommand, Options: opts},
	}}
	return i, data
}

func strOpt(name, v string) *discordgo.ApplicationCommandInteractionDataOption {
	return &discordgo.ApplicationCommandInteractionDataOption{Name: name, Type: discordgo.ApplicationCommandOptionString, Value: v}
}

func TestScheduleNewCallsTheServerAsTheInvoker(t *testing.T) {
	f, srv := newSchedAPI(t)
	h := NewHandler(Config{ClientBaseURL: "https://cmd.example"}, NewServerClient(srv.URL, "admin"), slog.Default())
	i, data := schedInteraction(scheduleNew, strOpt("name", "Friday pod"), strOpt("date", "2026-12-18"), strOpt("time", "7:30pm"),
		&discordgo.ApplicationCommandInteractionDataOption{Name: "players", Type: discordgo.ApplicationCommandOptionInteger, Value: float64(3)})
	resp := h.scheduleReply(t.Context(), i, data)
	// No zone given: the last plan's zone, read first.
	if len(f.got) != 2 || f.got[0] != "GET /scheduled?as_discord_id="+memberID || f.got[1] != "POST /scheduled?as_discord_id="+memberID {
		t.Fatalf("calls = %v", f.got)
	}
	london, _ := time.LoadLocation("Europe/London")
	want := time.Date(2026, 12, 18, 19, 30, 0, 0, london).UnixMilli()
	if f.lastBody["starts_at"] != float64(want) || f.lastBody["zone"] != "Europe/London" || f.lastBody["players"] != float64(3) {
		t.Errorf("body = %v", f.lastBody)
	}
	if resp.Data.Flags&discordgo.MessageFlagsEphemeral != 0 || !strings.Contains(resp.Data.Embeds[0].Description, "https://cmd.example/#/scheduled/p9") {
		t.Errorf("reply = %+v", resp.Data)
	}

	// A refusal is shown as the server words it, only to the invoker.
	f.status = http.StatusConflict
	resp = h.scheduleReply(t.Context(), i, data)
	if resp.Data.Flags&discordgo.MessageFlagsEphemeral == 0 || !strings.Contains(resp.Data.Content, "3 upcoming") {
		t.Errorf("refusal = %+v", resp.Data)
	}
}

func TestScheduleListAndCancel(t *testing.T) {
	f, srv := newSchedAPI(t)
	h := NewHandler(Config{ClientBaseURL: "https://cmd.example"}, NewServerClient(srv.URL, "admin"), slog.Default())
	i, data := schedInteraction(scheduleList)
	resp := h.scheduleReply(t.Context(), i, data)
	if !strings.Contains(resp.Data.Content, "Friday pod") || strings.Contains(resp.Data.Content, "Someone's") {
		t.Errorf("list = %q", resp.Data.Content)
	}
	i, data = schedInteraction(scheduleCancel, strOpt("table", "p1"))
	resp = h.scheduleReply(t.Context(), i, data)
	if f.got[len(f.got)-1] != "DELETE /scheduled/p1?as_discord_id="+memberID || !strings.Contains(resp.Data.Content, "Cancelled") {
		t.Errorf("cancel: %v %q", f.got, resp.Data.Content)
	}
	// The cancel autocomplete offers only the invoker's own plans.
	i, data = schedInteraction(scheduleCancel, &discordgo.ApplicationCommandInteractionDataOption{
		Name: "table", Type: discordgo.ApplicationCommandOptionString, Value: "", Focused: true})
	if got := h.scheduleAutocomplete(t.Context(), i, data); len(got) != 1 || got[0].Value != "p1" {
		t.Errorf("table choices = %+v", got)
	}
}

func TestScheduleParsing(t *testing.T) {
	for _, tc := range []struct {
		clock string
		h, m  int
		ok    bool
	}{
		{"19:30", 19, 30, true}, {"7:30pm", 19, 30, true}, {"7pm", 19, 0, true}, {"12am", 0, 0, true},
		{"12:15 PM", 12, 15, true}, {"25:00", 0, 0, false}, {"13pm", 0, 0, false}, {"noon", 0, 0, false},
	} {
		h, m, ok := parseClock(tc.clock)
		if ok != tc.ok || (ok && (h != tc.h || m != tc.m)) {
			t.Errorf("parseClock(%q) = %d:%d %v", tc.clock, h, m, ok)
		}
	}
	if _, err := parseScheduleTime("2026-12-18", "19:30", "Mars/Olympus"); err == nil {
		t.Error("an unknown zone was accepted")
	}
	if _, err := parseScheduleTime("18/12/2026", "19:30", "UTC"); err == nil {
		t.Error("a date in another form was accepted")
	}
}

func TestScheduleAutocompletes(t *testing.T) {
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	days := dateChoices(now, "")
	if len(days) != 25 || days[0].Value != "2026-12-13" {
		t.Errorf("dates = %d, first %v", len(days), days[0].Value)
	}
	if got := dateChoices(now, "fri"); len(got) == 0 || !strings.Contains(got[0].Name, "Fri") {
		t.Errorf("dates matching fri = %+v", got)
	}
	if z := zoneChoices("", "Asia/Tokyo"); z[0].Value != "Asia/Tokyo" {
		t.Errorf("the last zone is not first: %v", z[0].Value)
	}
	if z := zoneChoices("new york", ""); len(z) != 1 || z[0].Value != "America/New_York" {
		t.Errorf("zones for new york = %+v", z)
	}
	if z := zoneChoices("America/Boise", ""); len(z) == 0 || z[0].Value != "America/Boise" {
		t.Errorf("a full IANA name typed = %+v", z)
	}
}

func TestGamesListsTheScheduledTables(t *testing.T) {
	resp := withScheduled(ephemeralResponse("No games right now. Run `/c2-invite` to start one."), []SchedulePlan{
		{ID: "p1", Name: "Friday pod", StartsAt: 1797600000000, Players: 4, Status: "scheduled", OpenSeats: 2, Waitlist: 1},
		{ID: "p2", Name: "Gone", Status: "cancelled"},
	}, "https://cmd.example")
	c := resp.Data.Content
	if !strings.Contains(c, "**Scheduled:**") || !strings.Contains(c, "2 of 3 seats open · 1 waiting") || strings.Contains(c, "Gone") {
		t.Errorf("content = %q", c)
	}
}
